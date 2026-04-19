package configs

import (
	"os"
	"strconv"
)

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type QueueConfig struct {
	Redis           RedisConfig
	MaxRetries      int
	RetryDelays     []int
	WorkerCount     int
	QueueName       string
	ProcessingQueue string
	FailedQueue     string
}

func LoadQueueConfig() *QueueConfig {
	maxRetries := 3
	if env := os.Getenv("QUEUE_MAX_RETRIES"); env != "" {
		if val, err := strconv.Atoi(env); err == nil && val > 0 {
			maxRetries = val
		}
	}

	workerCount := 5
	if env := os.Getenv("QUEUE_WORKER_COUNT"); env != "" {
		if val, err := strconv.Atoi(env); err == nil && val > 0 {
			workerCount = val
		}
	}

	retryDelays := []int{1, 2, 4}
	if env := os.Getenv("QUEUE_RETRY_DELAYS"); env != "" {
		var delays []int
		for _, d := range []byte(env) {
			if d >= '0' && d <= '9' {
				delays = append(delays, int(d-'0'))
			}
		}
		if len(delays) > 0 {
			retryDelays = delays
		}
	}

	queueName := "openolah:tasks"
	if env := os.Getenv("QUEUE_NAME"); env != "" {
		queueName = env
	}

	redisAddr := "localhost:6379"
	if env := os.Getenv("REDIS_ADDR"); env != "" {
		redisAddr = env
	}

	redisPassword := ""
	if env := os.Getenv("REDIS_PASSWORD"); env != "" {
		redisPassword = env
	}

	redisDB := 0
	if env := os.Getenv("REDIS_DB"); env != "" {
		if val, err := strconv.Atoi(env); err == nil {
			redisDB = val
		}
	}

	return &QueueConfig{
		Redis: RedisConfig{
			Addr:     redisAddr,
			Password: redisPassword,
			DB:       redisDB,
		},
		MaxRetries:      maxRetries,
		RetryDelays:     retryDelays,
		WorkerCount:     workerCount,
		QueueName:       queueName,
		ProcessingQueue: queueName + ":processing",
		FailedQueue:     queueName + ":failed",
	}
}
