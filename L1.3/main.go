package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("worker %d got %d\n", id, job)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run main.go <num_workers>")
		return
	}
	n, _ := strconv.Atoi(os.Args[1])

	jobs := make(chan int)

	var wg sync.WaitGroup
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go worker(i, jobs, &wg)
	}

	for i := 0; i < 100; i++ {
		jobs <- i
	}

	close(jobs)
	wg.Wait()
}