package reconciler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

type Reconciler interface {
	Name() string
	Reconcile(ctx context.Context) error
}

type EventType string

const (
	EventTypeCreate EventType = "CREATE"
	EventTypeUpdate EventType = "UPDATE"
	EventTypeDelete EventType = "DELETE"
)

type ReconcileEvent struct {
	Type      EventType
	Resource  string
	Key       string
	Data      interface{}
	Timestamp time.Time
}

type ReconcileTask struct {
	ReconcilerName string
	Key            string
	Event          ReconcileEvent
	Retries        int
	MaxRetries     int
	CreatedAt      time.Time
}

type RetryPolicy struct {
	MaxRetries    int
	BaseDelay     time.Duration
	MaxDelay      time.Duration
	BackoffFactor float64
}

func NewRetryPolicy(maxRetries int) *RetryPolicy {
	return &RetryPolicy{
		MaxRetries:    maxRetries,
		BaseDelay:     1 * time.Second,
		MaxDelay:      10 * time.Second,
		BackoffFactor: 2.0,
	}
}

func (r *RetryPolicy) GetDelay(retries int) time.Duration {
	delay := r.BaseDelay
	for i := 0; i < retries; i++ {
		delay = time.Duration(float64(delay) * r.BackoffFactor)
		if delay > r.MaxDelay {
			delay = r.MaxDelay
		}
	}
	return delay
}

type ReconciliationManager struct {
	reconcilers map[string]Reconciler
	events      chan ReconcileEvent
	stopCh      chan struct{}
	wg          sync.WaitGroup
	mu          sync.RWMutex
	interval    time.Duration
	retryPolicy *RetryPolicy
}

func NewReconciliationManager(interval time.Duration) *ReconciliationManager {
	return &ReconciliationManager{
		reconcilers: make(map[string]Reconciler),
		events:      make(chan ReconcileEvent, 1000),
		stopCh:      make(chan struct{}),
		interval:    interval,
		retryPolicy: NewRetryPolicy(3),
	}
}

func (rm *ReconciliationManager) Register(reconciler Reconciler) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.reconcilers[reconciler.Name()] = reconciler
	log.Printf("Registered reconciler: %s", reconciler.Name())
}

func (rm *ReconciliationManager) TriggerEvent(event ReconcileEvent) {
	select {
	case rm.events <- event:
	default:
		log.Printf("Event channel full, dropping event: %s %s", event.Type, event.Resource)
	}
}

func (rm *ReconciliationManager) Start(ctx context.Context) {
	rm.wg.Add(1)
	go rm.eventLoop(ctx)

	rm.wg.Add(1)
	go rm.periodicReconcile(ctx)

	log.Printf("Reconciliation manager started with interval: %v", rm.interval)
}

func (rm *ReconciliationManager) Stop() {
	close(rm.stopCh)
	rm.wg.Wait()
	log.Println("Reconciliation manager stopped")
}

func (rm *ReconciliationManager) eventLoop(ctx context.Context) {
	defer rm.wg.Done()

	for {
		select {
		case <-rm.stopCh:
			return
		case <-ctx.Done():
			return
		case event := <-rm.events:
			rm.processEvent(ctx, event)
		}
	}
}

func (rm *ReconciliationManager) processEvent(ctx context.Context, event ReconcileEvent) {
	rm.mu.RLock()
	reconciler, ok := rm.reconcilers[event.Resource]
	rm.mu.RUnlock()

	if !ok {
		log.Printf("No reconciler found for resource: %s", event.Resource)
		return
	}

	err := rm.reconcileWithRetry(ctx, reconciler, event.Key)
	if err != nil {
		log.Printf("Failed to reconcile %s %s: %v", event.Resource, event.Key, err)
	}
}

func (rm *ReconciliationManager) reconcileWithRetry(ctx context.Context, reconciler Reconciler, key string) error {
	var lastErr error
	retries := 0

	for retries <= rm.retryPolicy.MaxRetries {
		if retries > 0 {
			delay := rm.retryPolicy.GetDelay(retries)
			log.Printf("Retry %d/%d for %s %s after %v", retries, rm.retryPolicy.MaxRetries, reconciler.Name(), key, delay)
			time.Sleep(delay)
		}

		err := reconciler.Reconcile(ctx)
		if err == nil {
			if retries > 0 {
				log.Printf("Succeeded on retry %d for %s %s", retries, reconciler.Name(), key)
			}
			return nil
		}

		lastErr = err
		retries++

		if retries > rm.retryPolicy.MaxRetries {
			break
		}
	}

	return fmt.Errorf("failed after %d retries: %w", rm.retryPolicy.MaxRetries, lastErr)
}

func (rm *ReconciliationManager) periodicReconcile(ctx context.Context) {
	defer rm.wg.Done()

	ticker := time.NewTicker(rm.interval)
	defer ticker.Stop()

	for {
		select {
		case <-rm.stopCh:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			rm.runPeriodicReconcile(ctx)
		}
	}
}

func (rm *ReconciliationManager) runPeriodicReconcile(ctx context.Context) {
	rm.mu.RLock()
	reconcilers := make([]Reconciler, 0, len(rm.reconcilers))
	for _, r := range rm.reconcilers {
		reconcilers = append(reconcilers, r)
	}
	rm.mu.RUnlock()

	log.Printf("Starting periodic reconciliation for %d reconcilers", len(reconcilers))

	for _, reconciler := range reconcilers {
		func() {
			ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()

			if err := reconciler.Reconcile(ctx); err != nil {
				log.Printf("Periodic reconciliation failed for %s: %v", reconciler.Name(), err)
			}
		}()
	}

	log.Printf("Completed periodic reconciliation")
}

func (rm *ReconciliationManager) ReconcileAll(ctx context.Context) error {
	rm.mu.RLock()
	reconcilers := make([]Reconciler, 0, len(rm.reconcilers))
	for _, r := range rm.reconcilers {
		reconcilers = append(reconcilers, r)
	}
	rm.mu.RUnlock()

	var errors []error
	for _, reconciler := range reconcilers {
		if err := reconciler.Reconcile(ctx); err != nil {
			errors = append(errors, fmt.Errorf("%s: %w", reconciler.Name(), err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("reconciliation errors: %v", errors)
	}

	return nil
}

func (rm *ReconciliationManager) ReconcileOne(ctx context.Context, resource, key string) error {
	rm.mu.RLock()
	reconciler, ok := rm.reconcilers[resource]
	rm.mu.RUnlock()

	if !ok {
		return fmt.Errorf("reconciler not found: %s", resource)
	}

	return reconciler.Reconcile(ctx)
}

type IdempotencyKey struct {
	Resource string
	Key      string
	Action   string
	Hash     string
}

type IdempotencyStore interface {
	Get(ctx context.Context, key string) (string, bool)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

type InMemoryIdempotencyStore struct {
	store map[string]string
	mu    sync.RWMutex
}

func NewInMemoryIdempotencyStore() *InMemoryIdempotencyStore {
	return &InMemoryIdempotencyStore{
		store: make(map[string]string),
	}
}

func (s *InMemoryIdempotencyStore) Get(ctx context.Context, key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.store[key]
	return val, ok
}

func (s *InMemoryIdempotencyStore) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[key] = value
	return nil
}

func (s *InMemoryIdempotencyStore) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.store, key)
	return nil
}
