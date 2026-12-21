package concurrencypatterns

import (
	"context"
	"sync"
)

type Pool struct {
	jobs    chan func()
	wg      sync.WaitGroup
	once    sync.Once
	mu      sync.Mutex
	closed  bool
	workers int
	stopped <-chan struct{}
}

func NewPool(workers int) *Pool {
	if workers < 1 {
		workers = 1
	}
	return &Pool{jobs: make(chan func()), workers: workers}
}

func (p *Pool) Start(ctx context.Context) {
	p.stopped = ctx.Done()

	for range p.workers {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case job, ok := <-p.jobs:
					if !ok {
						return
					}
					job()
				case <-ctx.Done():
					return
				}
			}
		}()
	}
}

func (p *Pool) Submit(ctx context.Context, job func()) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return false
	}

	select {
	case p.jobs <- job:
		return true
	case <-ctx.Done():
		return false
	case <-p.stopped:
		return false
	}
}

func (p *Pool) Shutdown() {
	p.once.Do(func() {
		p.mu.Lock()
		p.closed = true
		close(p.jobs)
		p.mu.Unlock()
	})
	p.wg.Wait()
}
