package cache

import (
	"context"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}, opts ...Option) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
}

type cacheItem struct {
	value      interface{}
	expiration time.Time
}

func DefaultTTL() time.Duration {
	return 5 * time.Minute
}

type CacheOptions struct {
	Addr     string
	Password string
	DB       int
}

type CacheOption func(*CacheOptions)

func WithRedisAddr(addr string) CacheOption {
	return func(o *CacheOptions) {
		o.Addr = addr
	}
}

func WithRedisPassword(password string) CacheOption {
	return func(o *CacheOptions) {
		o.Password = password
	}
}

func WithRedisDB(db int) CacheOption {
	return func(o *CacheOptions) {
		o.DB = db
	}
}

func NewCache(cacheType string, opts ...CacheOption) (Cache, error) {
	switch cacheType {
	case "memory":
		return NewMemoryCache(), nil
	case "redis":
		options := &CacheOptions{
			Addr:     "localhost:6379",
			Password: "",
			DB:       0,
		}
		for _, opt := range opts {
			opt(options)
		}
		return NewRedisCache(options.Addr, options.Password, options.DB)
	default:
		return NewMemoryCache(), nil
	}
}
