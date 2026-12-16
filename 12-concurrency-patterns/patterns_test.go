package concurrencypatterns

import (
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestProcessAll(t *testing.T) {
	got := ProcessAll([]string{"go", "rust", "c"}, 2, strings.ToUpper)
	slices.Sort(got)
	if !slices.Equal(got, []string{"C", "GO", "RUST"}) {
		t.Errorf("ProcessAll = %v", got)
	}
}

func TestProcessWithStats(t *testing.T) {
	out, stats := ProcessWithStats([]string{"1", "x", "3"}, 2, func(s string) (string, error) {
		if s == "x" {
			return "", errors.New("geçersiz")
		}
		return "ok-" + s, nil
	})

	slices.Sort(out)
	success, failure := stats.Snapshot()
	if !slices.Equal(out, []string{"ok-1", "ok-3"}) || success != 2 || failure != 1 {
		t.Errorf("out = %v, success = %d, failure = %d", out, success, failure)
	}
}

func TestMergeAndPipeline(t *testing.T) {
	var merged []int
	for v := range Merge(Gen(1, 2), Gen(10)) {
		merged = append(merged, v)
	}
	slices.Sort(merged)
	if !slices.Equal(merged, []int{1, 2, 10}) {
		t.Errorf("Merge = %v", merged)
	}

	var piped []int
	for v := range FilterEven(Square(Gen(1, 2, 3, 4))) {
		piped = append(piped, v)
	}
	if !slices.Equal(piped, []int{4, 16}) {
		t.Errorf("pipeline = %v", piped)
	}
}

func TestLimitConcurrency(t *testing.T) {
	var running, peak, done atomic.Int32

	tasks := make([]func(), 9)
	for i := range tasks {
		tasks[i] = func() {
			n := running.Add(1)
			for {
				old := peak.Load()
				if n <= old || peak.CompareAndSwap(old, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			running.Add(-1)
			done.Add(1)
		}
	}

	LimitConcurrency(tasks, 3)

	if done.Load() != 9 || peak.Load() > 3 {
		t.Errorf("done = %d, peak = %d (en fazla 3 olmalı)", done.Load(), peak.Load())
	}
}
