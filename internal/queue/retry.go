package queue

import (
	"context"
	"log"
	"time"

	"openolah/configs"
)

type RetryManager struct {
	maxRetries  int
	retryDelays []int
	queue       *RedisQueue
}

func NewRetryManager(cfg *configs.QueueConfig, queue *RedisQueue) *RetryManager {
	return &RetryManager{
		maxRetries:  cfg.MaxRetries,
		retryDelays: cfg.RetryDelays,
		queue:       queue,
	}
}

func (r *RetryManager) GetRetryDelay(retryCount int) time.Duration {
	if retryCount >= len(r.retryDelays) {
		return time.Duration(r.retryDelays[len(r.retryDelays)-1]) * time.Second
	}
	return time.Duration(r.retryDelays[retryCount]) * time.Second
}

func (r *RetryManager) HandleRetry(ctx context.Context, task *Task) error {
	task.Retries++

	if task.Retries >= r.maxRetries {
		log.Printf("Task %s exceeded max retries, moving to failed queue", task.ID)
		failedAt := time.Now()
		task.FailedAt = &failedAt
		return r.queue.MoveToFailed(ctx, *task)
	}

	delay := r.GetRetryDelay(task.Retries)
	log.Printf("Task %s will be retried in %v (retry %d/%d)", task.ID, delay, task.Retries, r.maxRetries)

	time.Sleep(delay)

	task.Error = ""
	return r.queue.Enqueue(ctx, *task)
}

func (r *RetryManager) MaxRetries() int {
	return r.maxRetries
}
