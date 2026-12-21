package concurrencypatterns

import (
	"context"
	"time"
)

type Limiter struct {
	ticker *time.Ticker
}

func NewLimiter(interval time.Duration) *Limiter {
	return &Limiter{ticker: time.NewTicker(interval)}
}

func (l *Limiter) Wait(ctx context.Context) error {
	select {
	case <-l.ticker.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *Limiter) Stop() {
	l.ticker.Stop()
}

func RateLimited[T any](ctx context.Context, items []T, interval time.Duration, fn func(T)) error {
	l := NewLimiter(interval)
	defer l.Stop()

	for _, item := range items {
		if err := l.Wait(ctx); err != nil {
			return err
		}
		fn(item)
	}
	return nil
}
