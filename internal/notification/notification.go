package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"openolah/internal/queue"
)

type NotificationType string

const (
	NotificationTypeComment NotificationType = "comment"
	NotificationTypeReply   NotificationType = "reply"
	NotificationTypeSystem  NotificationType = "system"
)

type Notification struct {
	ID        string          `json:"id"`
	Type      NotificationType `json:"type"`
	Title     string          `json:"title"`
	Content   string          `json:"content"`
	UserID    uint            `json:"user_id"`
	Channel   string          `json:"channel"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	ReadAt    *time.Time      `json:"read_at,omitempty"`
}

type Subscriber struct {
	UserID    uint
	Channels  []string
	Filter    func(n *Notification) bool
	CallBack  func(n *Notification)
}

type NotificationChannel interface {
	Send(ctx context.Context, notification *Notification) error
	Name() string
}

type NotificationCenter struct {
	queue         queue.Queue
	channels      map[string]NotificationChannel
	subscribers   map[uint][]Subscriber
	subscriberMux sync.RWMutex
	workerCount   int
	stopCh        chan struct{}
	wg            sync.WaitGroup
}

func NewNotificationCenter(q queue.Queue, workerCount int) *NotificationCenter {
	return &NotificationCenter{
		queue:        q,
		channels:     make(map[string]NotificationChannel),
		subscribers:  make(map[uint][]Subscriber),
		workerCount:  workerCount,
		stopCh:       make(chan struct{}),
	}
}

func (nc *NotificationCenter) RegisterChannel(channel NotificationChannel) {
	nc.channels[channel.Name()] = channel
}

func (nc *NotificationCenter) Subscribe(userID uint, channels []string, filter func(n *Notification) bool, callback func(n *Notification)) {
	nc.subscriberMux.Lock()
	defer nc.subscriberMux.Unlock()

	subscriber := Subscriber{
		UserID:   userID,
		Channels: channels,
		Filter:   filter,
		CallBack: callback,
	}

	nc.subscribers[userID] = append(nc.subscribers[userID], subscriber)
}

func (nc *NotificationCenter) Unsubscribe(userID uint) {
	nc.subscriberMux.Lock()
	defer nc.subscriberMux.Unlock()

	delete(nc.subscribers, userID)
}

func (nc *NotificationCenter) Send(ctx context.Context, notification *Notification) error {
	if notification.ID == "" {
		notification.ID = fmt.Sprintf("notif_%d_%d", time.Now().UnixNano(), notification.UserID)
	}
	notification.CreatedAt = time.Now()

	payload := map[string]interface{}{
		"notification": notification,
	}

	task := queue.NewTask("", "notification_send", payload, 3)
	if err := nc.queue.Enqueue(ctx, task); err != nil {
		return fmt.Errorf("failed to enqueue notification: %w", err)
	}

	return nil
}

func (nc *NotificationCenter) SendSync(ctx context.Context, notification *Notification) error {
	if notification.ID == "" {
		notification.ID = fmt.Sprintf("notif_%d_%d", time.Now().UnixNano(), notification.UserID)
	}
	notification.CreatedAt = time.Now()

	channel, ok := nc.channels[notification.Channel]
	if !ok {
		return fmt.Errorf("channel %s not found", notification.Channel)
	}

	return channel.Send(ctx, notification)
}

func (nc *NotificationCenter) Start(ctx context.Context) {
	for i := 0; i < nc.workerCount; i++ {
		nc.wg.Add(1)
		go nc.worker(ctx, i)
	}
	log.Printf("Notification center started with %d workers", nc.workerCount)
}

func (nc *NotificationCenter) Stop() {
	close(nc.stopCh)
	nc.wg.Wait()
	log.Println("Notification center stopped")
}

func (nc *NotificationCenter) worker(ctx context.Context, id int) {
	defer nc.wg.Done()

	for {
		select {
		case <-nc.stopCh:
			return
		case <-ctx.Done():
			return
		default:
			task, err := nc.queue.Dequeue(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				time.Sleep(100 * time.Millisecond)
				continue
			}

			nc.processTask(ctx, task)
		}
	}
}

func (nc *NotificationCenter) processTask(ctx context.Context, task *queue.Task) {
	notifData, ok := task.Payload["notification"]
	if !ok {
		log.Printf("Task %s: notification data not found", task.ID)
		nc.queue.Ack(ctx, task.ID)
		return
	}

	notifBytes, err := json.Marshal(notifData)
	if err != nil {
		log.Printf("Task %s: failed to marshal notification: %v", task.ID, err)
		nc.queue.Ack(ctx, task.ID)
		return
	}

	var notification Notification
	if err := json.Unmarshal(notifBytes, &notification); err != nil {
		log.Printf("Task %s: failed to unmarshal notification: %v", task.ID, err)
		nc.queue.Ack(ctx, task.ID)
		return
	}

	channel, ok := nc.channels[notification.Channel]
	if !ok {
		log.Printf("Task %s: channel %s not found", task.ID, notification.Channel)
		nc.queue.Ack(ctx, task.ID)
		return
	}

	start := time.Now()
	if err := channel.Send(ctx, &notification); err != nil {
		log.Printf("Task %s: failed to send notification: %v", task.ID, err)
		if task.Retries < task.MaxRetries {
			task.Retries++
			nc.queue.Enqueue(ctx, *task)
		} else {
			if mover, ok := nc.queue.(interface{ MoveToFailed(context.Context, queue.Task) error }); ok {
				mover.MoveToFailed(ctx, *task)
			}
		}
		return
	}

	elapsed := time.Since(start)
	if elapsed > time.Second {
		log.Printf("Task %s: notification send took %v (SLA: 1s)", task.ID, elapsed)
	}

	nc.notifySubscribers(&notification)
	nc.queue.Ack(ctx, task.ID)
}

func (nc *NotificationCenter) notifySubscribers(notification *Notification) {
	nc.subscriberMux.RLock()
	defer nc.subscriberMux.RUnlock()

	subscribers, ok := nc.subscribers[notification.UserID]
	if !ok {
		return
	}

	for _, sub := range subscribers {
		for _, ch := range sub.Channels {
			if ch == notification.Channel || ch == "*" {
				if sub.Filter == nil || sub.Filter(notification) {
					go sub.CallBack(notification)
				}
				break
			}
		}
	}
}

func (nc *NotificationCenter) GetSubscribers(userID uint) []Subscriber {
	nc.subscriberMux.RLock()
	defer nc.subscriberMux.RUnlock()

	return nc.subscribers[userID]
}
