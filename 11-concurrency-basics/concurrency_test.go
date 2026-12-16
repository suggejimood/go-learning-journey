package concurrencybasics

import (
	"slices"
	"strconv"
	"sync"
	"testing"
)

func TestParallelSquares(t *testing.T) {
	if got := ParallelSquares([]int{1, 2, 3, 4, 5}); !slices.Equal(got, []int{1, 4, 9, 16, 25}) {
		t.Errorf("ParallelSquares = %v", got)
	}
}

func TestChannels(t *testing.T) {
	if got := Collect(Generate(5)); !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
		t.Errorf("Collect(Generate(5)) = %v", got)
	}
	if got := PingPong(3); len(got) != 3 {
		t.Errorf("PingPong(3) = %v", got)
	}
	if got := BufferDemo(3); got != 3 {
		t.Errorf("BufferDemo(3) = %d", got)
	}
}

func TestCounters(t *testing.T) {
	if got := CounterMutex(50, 1000); got != 50000 {
		t.Errorf("CounterMutex = %d", got)
	}
	if got := CounterAtomic(50, 1000); got != 50000 {
		t.Errorf("CounterAtomic = %d", got)
	}
}

func TestSafeMapConcurrent(t *testing.T) {
	m := NewSafeMap[string, int]()
	var wg sync.WaitGroup

	for i := range 100 {
		wg.Add(2)
		go func() { defer wg.Done(); m.Set(strconv.Itoa(i), i) }()
		go func() { defer wg.Done(); m.Get("0") }()
	}
	wg.Wait()

	if m.Len() != 100 {
		t.Errorf("Len = %d, want 100", m.Len())
	}
}

func TestGetConfigOnce(t *testing.T) {
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); GetConfig() }()
	}
	wg.Wait()

	if ConfigLoadCount() != 1 {
		t.Errorf("config %d kez yüklendi, want 1", ConfigLoadCount())
	}
}
