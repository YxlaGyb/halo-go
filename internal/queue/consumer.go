package queue

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"openolah/configs"
)

type TaskHandler func(ctx context.Context, task *Task) error
type FailureCallback func(ctx context.Context, task *Task, err error)

type Consumer struct {
	queue           *RedisQueue
	retryManager    *RetryManager
	workerCount     int
	taskHandler     TaskHandler
	failureCallback FailureCallback
	stopCh          chan struct{}
	wg              sync.WaitGroup
}

func NewConsumer(queue *RedisQueue, retryManager *RetryManager, workerCount int) *Consumer {
	return &Consumer{
		queue:        queue,
		retryManager: retryManager,
		workerCount:  workerCount,
		stopCh:       make(chan struct{}),
	}
}

func (c *Consumer) SetTaskHandler(handler TaskHandler) {
	c.taskHandler = handler
}

func (c *Consumer) SetFailureCallback(callback FailureCallback) {
	c.failureCallback = callback
}

func (c *Consumer) Start(ctx context.Context) error {
	if c.taskHandler == nil {
		return fmt.Errorf("task handler not set")
	}

	log.Printf("Starting consumer with %d workers", c.workerCount)

	for i := 0; i < c.workerCount; i++ {
		c.wg.Add(1)
		go c.worker(ctx, i)
	}

	return nil
}

func (c *Consumer) Stop() {
	log.Println("Stopping consumer...")
	close(c.stopCh)
	c.wg.Wait()
	log.Println("Consumer stopped")
}

func (c *Consumer) worker(ctx context.Context, id int) {
	defer c.wg.Done()
	log.Printf("Worker %d started", id)

	for {
		select {
		case <-c.stopCh:
			log.Printf("Worker %d stopped", id)
			return
		default:
		}

		task, err := c.queue.Dequeue(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Printf("Worker %d: context cancelled", id)
				return
			}
			continue
		}

		if task != nil {
			c.processTask(ctx, task, id)
		}
	}
}

func (c *Consumer) processTask(ctx context.Context, task *Task, workerID int) {
	log.Printf("Worker %d processing task %s (type: %s)", workerID, task.ID, task.Type)

	processedAt := time.Now()
	task.ProcessedAt = &processedAt

	err := c.taskHandler(ctx, task)
	if err != nil {
		log.Printf("Worker %d: task %s failed: %v", workerID, task.ID, err)
		task.Error = err.Error()

		if c.retryManager != nil {
			retryErr := c.retryManager.HandleRetry(ctx, task)
			if retryErr != nil {
				log.Printf("Worker %d: failed to handle retry for task %s: %v", workerID, task.ID, retryErr)
			}
		}

		if c.failureCallback != nil {
			c.failureCallback(ctx, task, err)
		}
		return
	}

	if err := c.queue.Ack(ctx, task.ID); err != nil {
		log.Printf("Worker %d: failed to ack task %s: %v", workerID, task.ID, err)
	}

	log.Printf("Worker %d: task %s completed successfully", workerID, task.ID)
}

func StartWorkerPool(ctx context.Context, queue *RedisQueue, cfg *configs.QueueConfig, handler TaskHandler, failureCallback FailureCallback) (*Consumer, error) {
	queueImpl, err := NewRedisQueue(cfg)
	if err != nil {
		return nil, err
	}

	retryManager := NewRetryManager(cfg, queueImpl)

	consumer := NewConsumer(queueImpl, retryManager, cfg.WorkerCount)
	consumer.SetTaskHandler(handler)
	if failureCallback != nil {
		consumer.SetFailureCallback(failureCallback)
	}

	if err := consumer.Start(ctx); err != nil {
		return nil, err
	}

	return consumer, nil
}
