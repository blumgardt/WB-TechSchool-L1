package main

import (
	"fmt"
	"sync"
)

func main () {
	var arr = [5]int{2, 4, 6, 8, 10}


	var wg sync.WaitGroup

	for _, v := range arr {
		wg.Add(1)
		go func(num int) {
			defer wg.Done()
			fmt.Println(num * num)
		}(v)
	}

	wg.Wait()
	fmt.Println("Все горутины завершили работу")
}