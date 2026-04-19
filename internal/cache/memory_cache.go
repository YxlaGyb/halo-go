package cache

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("key not found")
)

type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		items: make(map[string]cacheItem),
	}
}

func (m *MemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, ok := m.items[key]
	if !ok {
		return nil, ErrNotFound
	}

	if time.Now().After(item.expiration) {
		return nil, ErrNotFound
	}

	return item.value, nil
}

func (m *MemoryCache) Set(ctx context.Context, key string, value interface{}, opts ...Option) error {
	options := applyOptions(opts...)

	m.mu.Lock()
	defer m.mu.Unlock()

	m.items[key] = cacheItem{
		value:      value,
		expiration: time.Now().Add(options.TTL),
	}

	return nil
}

func (m *MemoryCache) Delete(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.items, key)
	return nil
}

func (m *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, ok := m.items[key]
	if !ok {
		return false, nil
	}

	if time.Now().After(item.expiration) {
		return false, nil
	}

	return true, nil
}

func (m *MemoryCache) GetJSON(ctx context.Context, key string, dest interface{}) error {
	val, err := m.Get(ctx, key)
	if err != nil {
		return err
	}

	data, ok := val.(string)
	if !ok {
		return errors.New("invalid cache value type")
	}

	return json.Unmarshal([]byte(data), dest)
}

func (m *MemoryCache) SetJSON(ctx context.Context, key string, value interface{}, opts ...Option) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return m.Set(ctx, key, string(data), opts...)
}
