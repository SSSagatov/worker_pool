package main

import (
	"fmt"
	"sync"
)

func WorkerPool(jobs <-chan []int, wg *sync.WaitGroup, result chan<- string) {
	defer wg.Done()
	res := 0
	for job := range jobs {
		for _, v := range job {
			res += v
		}
		result <- fmt.Sprintf("%v: %d", job, res)
	}
}

func main() {
	a := []int{10, 20, 30, 40, 50}
	b := []int{1, 2, 3, 4, 5}
	c := []int{2, 4, 6, 8, 10, 12}

	jobs := make(chan []int)
	result := make(chan string)

	var wg sync.WaitGroup
	worker := 3

	for i := 0; i < worker; i++ {
		wg.Add(1)
		go WorkerPool(jobs, &wg, result)
	}
	go func() {
		jobs <- a
		jobs <- b
		jobs <- c
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(result)
	}()

	for r := range result {
		fmt.Println(r)
	}
}
