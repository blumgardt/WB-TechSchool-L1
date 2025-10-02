package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
)

// context.Context потому что:
// 1) Единый сигнал отмены уходит всем воркерам сразу — нет гонок, нет «висячих» горутин
// 2) Расширяемость: дальше легко прокинуть ctx в сетевые/дисковые вызовы с http, db, exec и т.д.

func worker(id int, ctx context.Context, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-jobs:
			if !ok {
				return
			}
			fmt.Printf("worker %d: %d\n", id, v)
		}
	}
}

func main() {
	n := 4
	if len(os.Args) > 1 {
		if x, err := strconv.Atoi(os.Args[1]); err == nil && x > 0 {
			n = x
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	jobs := make(chan int, 128)
	var wg sync.WaitGroup

	wg.Add(n)
	for i := 1; i <= n; i++ {
		go worker(i, ctx, jobs, &wg)
	}

	next := 0
	produce:
		for {
			select {
			case <-ctx.Done():
				break produce
			case jobs <- next:
				next++
			}
		}

	close(jobs)
	wg.Wait()
}