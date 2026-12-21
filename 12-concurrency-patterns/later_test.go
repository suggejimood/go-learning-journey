package concurrencypatterns

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestWaitWithTimeout(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 7
	if v, err := WaitWithTimeout(ch, 50*time.Millisecond); v != 7 || err != nil {
		t.Errorf("hazır değer: v = %d, err = %v", v, err)
	}

	empty := make(chan int)
	if _, err := WaitWithTimeout(empty, 20*time.Millisecond); !errors.Is(err, ErrTimeout) {
		t.Errorf("boş channel: err = %v, ErrTimeout bekleniyordu", err)
	}

	slow := func() int { time.Sleep(100 * time.Millisecond); return 1 }
	if _, err := DoWithTimeout(slow, 20*time.Millisecond); !errors.Is(err, ErrTimeout) {
		t.Errorf("yavaş iş: err = %v", err)
	}
}

func TestNonBlocking(t *testing.T) {
	ch := make(chan int, 1)
	if !TrySend(ch, 1) {
		t.Error("boş buffer'a gönderim başarısız")
	}
	if TrySend(ch, 2) {
		t.Error("dolu buffer'a gönderim başarılı olmamalı")
	}
	if v, ok := TryReceive(ch); !ok || v != 1 {
		t.Errorf("TryReceive = %d, %v", v, ok)
	}
	if _, ok := TryReceive(ch); ok {
		t.Error("boş channel'dan okuma başarılı olmamalı")
	}
}

func TestContextPipeline(t *testing.T) {
	got := TakeSquares(context.Background(), 4)
	if !slices.Equal(got, []int{1, 4, 9, 16}) {
		t.Errorf("TakeSquares = %v", got)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	if sum := SumUntilDone(ctx); sum <= 0 {
		t.Errorf("SumUntilDone = %d", sum)
	}
	if time.Since(start) > time.Second {
		t.Error("timeout pipeline'ı durdurmadı")
	}
}

func TestPoolShutdown(t *testing.T) {
	p := NewPool(3)
	p.Start(context.Background())

	var done atomic.Int64
	for range 10 {
		p.Submit(context.Background(), func() {
			time.Sleep(5 * time.Millisecond)
			done.Add(1)
		})
	}
	p.Shutdown()
	p.Shutdown()

	if done.Load() != 10 {
		t.Errorf("tamamlanan iş = %d, 10 bekleniyordu", done.Load())
	}
	if p.Submit(context.Background(), func() {}) {
		t.Error("kapandıktan sonra iş kabul edilmemeli")
	}
}

func TestFetchAll(t *testing.T) {
	ok := func(_ context.Context, id int) (string, error) {
		return string(rune('a' + id)), nil
	}
	got, err := FetchAll(context.Background(), []int{0, 1, 2}, ok)
	if err != nil || !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("FetchAll = %v, %v", got, err)
	}

	errBoom := errors.New("boom")
	var cancelled atomic.Int64
	failing := func(ctx context.Context, id int) (string, error) {
		if id == 0 {
			return "", errBoom
		}
		select {
		case <-ctx.Done():
			cancelled.Add(1)
			return "", ctx.Err()
		case <-time.After(time.Second):
			return "geç", nil
		}
	}
	start := time.Now()
	_, err = FetchAll(context.Background(), []int{0, 1, 2}, failing)
	if !errors.Is(err, errBoom) {
		t.Errorf("err = %v, boom bekleniyordu", err)
	}
	if cancelled.Load() != 2 || time.Since(start) > 500*time.Millisecond {
		t.Errorf("diğer işler iptal edilmedi: cancelled = %d", cancelled.Load())
	}
}

func TestRateLimited(t *testing.T) {
	var got []int
	start := time.Now()
	err := RateLimited(context.Background(), []int{1, 2, 3}, 20*time.Millisecond, func(v int) {
		got = append(got, v)
	})
	elapsed := time.Since(start)

	if err != nil || !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("RateLimited = %v, %v", got, err)
	}
	if elapsed < 55*time.Millisecond {
		t.Errorf("çok hızlı: %v", elapsed)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := RateLimited(ctx, []int{1}, time.Hour, func(int) {}); !errors.Is(err, context.Canceled) {
		t.Errorf("iptal: err = %v", err)
	}
}

func TestPoolStoppedByContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	p := NewPool(2)
	p.Start(ctx)
	cancel()
	time.Sleep(10 * time.Millisecond)

	if p.Submit(context.Background(), func() {}) {
		t.Error("context iptal edildikten sonra iş kabul edilmemeli")
	}
	p.Shutdown()
}
