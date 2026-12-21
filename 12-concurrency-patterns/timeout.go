package concurrencypatterns

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("zaman aşımı")

func WaitWithTimeout[T any](ch <-chan T, d time.Duration) (T, error) {
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(d):
		var zero T
		return zero, ErrTimeout
	}
}

func DoWithTimeout[T any](fn func() T, d time.Duration) (T, error) {
	result := make(chan T, 1)

	go func() {
		result <- fn()
	}()

	return WaitWithTimeout(result, d)
}
