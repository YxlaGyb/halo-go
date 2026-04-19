package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"

	"openolah/configs"
)

type Queue interface {
	Enqueue(ctx context.Context, task Task) error
	Dequeue(ctx context.Context) (*Task, error)
	Ack(ctx context.Context, taskID string) error
	Close() error
}

type RedisQueue struct {
	client          *redis.Client
	queueName       string
	processingQueue string
	failedQueue     string
}

func NewRedisQueue(cfg *configs.QueueConfig) (*RedisQueue, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisQueue{
		client:          client,
		queueName:       cfg.QueueName,
		processingQueue: cfg.ProcessingQueue,
		failedQueue:     cfg.FailedQueue,
	}, nil
}

func (r *RedisQueue) Enqueue(ctx context.Context, task Task) error {
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	return r.client.LPush(ctx, r.queueName, data).Err()
}

func (r *RedisQueue) Dequeue(ctx context.Context) (*Task, error) {
	result, err := r.client.BRPop(ctx, 0, r.queueName).Result()
	if err != nil {
		return nil, err
	}

	if len(result) < 2 {
		return nil, fmt.Errorf("invalid result from brpop")
	}

	var task Task
	if err := json.Unmarshal([]byte(result[1]), &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task: %w", err)
	}

	processingData, err := json.Marshal(task)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal task for processing: %w", err)
	}

	if err := r.client.LPush(ctx, r.processingQueue, processingData).Err(); err != nil {
		return nil, fmt.Errorf("failed to add to processing queue: %w", err)
	}

	return &task, nil
}

func (r *RedisQueue) Ack(ctx context.Context, taskID string) error {
	tasks, err := r.client.LRange(ctx, r.processingQueue, 0, -1).Result()
	if err != nil {
		return err
	}

	for _, taskData := range tasks {
		var task Task
		if err := json.Unmarshal([]byte(taskData), &task); err != nil {
			continue
		}
		if task.ID == taskID {
			return r.client.LRem(ctx, r.processingQueue, 1, taskData).Err()
		}
	}

	return nil
}

func (r *RedisQueue) MoveToFailed(ctx context.Context, task Task) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}
	return r.client.LPush(ctx, r.failedQueue, data).Err()
}

func (r *RedisQueue) Close() error {
	return r.client.Close()
}

func (r *RedisQueue) GetClient() *redis.Client {
	return r.client
}

func (r *RedisQueue) GetProcessingQueue() string {
	return r.processingQueue
}

func (r *RedisQueue) GetQueueName() string {
	return r.queueName
}
