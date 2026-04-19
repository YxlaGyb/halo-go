package cache

import "time"

type Option func(*Options)

type Options struct {
	TTL         time.Duration
	ExpiredFunc func(key string)
}

func WithTTL(ttl time.Duration) Option {
	return func(o *Options) {
		o.TTL = ttl
	}
}

func WithExpiredCallback(fn func(key string)) Option {
	return func(o *Options) {
		o.ExpiredFunc = fn
	}
}

func applyOptions(opts ...Option) *Options {
	options := &Options{
		TTL: DefaultTTL(),
	}
	for _, opt := range opts {
		opt(options)
	}
	return options
}
