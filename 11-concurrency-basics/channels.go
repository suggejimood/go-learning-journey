package concurrencybasics

func PingPong(n int) []string {
	ping := make(chan string)
	pong := make(chan string)
	done := make(chan []string)

	go func() {
		var log []string
		for i := 0; i < n; i++ {
			ping <- "ping"
			log = append(log, <-pong)
		}
		close(ping)
		done <- log
	}()

	go func() {
		for msg := range ping {
			pong <- msg + " → pong"
		}
	}()

	return <-done
}

func Generate(n int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for i := 1; i <= n; i++ {
			ch <- i
		}
	}()

	return ch
}

func Collect(ch <-chan int) []int {
	var result []int
	for v := range ch {
		result = append(result, v)
	}
	return result
}

func BufferDemo(capacity int) (sent int) {
	ch := make(chan int, capacity)

	for len(ch) < cap(ch) {
		ch <- sent
		sent++
	}

	return sent
}
