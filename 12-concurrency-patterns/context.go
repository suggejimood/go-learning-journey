package concurrencypatterns

import "context"

func GenCtx(ctx context.Context) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := 1; ; n++ {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

func SquareCtx(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			select {
			case out <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

func TakeSquares(ctx context.Context, n int) []int {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	out := make([]int, 0, n)
	for v := range SquareCtx(ctx, GenCtx(ctx)) {
		out = append(out, v)
		if len(out) == n {
			break
		}
	}
	return out
}

func SumUntilDone(ctx context.Context) int {
	sum := 0
	for v := range GenCtx(ctx) {
		sum += v
	}
	return sum
}
