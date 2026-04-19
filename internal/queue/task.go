package queue

import "time"

type Task struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Payload     map[string]interface{} `json:"payload"`
	Retries     int                    `json:"retries"`
	MaxRetries  int                    `json:"max_retries"`
	CreatedAt   time.Time              `json:"created_at"`
	ProcessedAt *time.Time             `json:"processed_at,omitempty"`
	FailedAt    *time.Time             `json:"failed_at,omitempty"`
	Error       string                 `json:"error,omitempty"`
}

func NewTask(id, taskType string, payload map[string]interface{}, maxRetries int) Task {
	return Task{
		ID:         id,
		Type:       taskType,
		Payload:    payload,
		MaxRetries: maxRetries,
		CreatedAt:  time.Now(),
	}
}
