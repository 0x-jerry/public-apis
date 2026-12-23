package cache

import (
	"sync"
	"time"
)

type entry[T any] struct {
	value     T
	expiresAt time.Time
}

type Cache[T any] struct {
	mu      sync.Mutex
	entries map[string]entry[T]
}

func New[T any]() *Cache[T] {
	return &Cache[T]{entries: map[string]entry[T]{}}
}

func (c *Cache[T]) Get(key string, ttl time.Duration, load func() (T, error)) (T, error) {
	c.mu.Lock()
	e, ok := c.entries[key]
	c.mu.Unlock()
	if ok && time.Now().Before(e.expiresAt) {
		return e.value, nil
	}

	value, err := load()
	if err != nil {
		var zero T
		return zero, err
	}

	c.mu.Lock()
	c.entries[key] = entry[T]{value: value, expiresAt: time.Now().Add(ttl)}
	c.mu.Unlock()
	return value, nil
}
