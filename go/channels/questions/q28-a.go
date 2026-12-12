//go:build ignore

// Question 28, variant A: the closer goroutine is gone, and each producer
// calls close(ch) after its loop.
//
// Run:    go run q28-a.go
// Answer: ANSWERS.md, under Q28
package main

import (
	"fmt"
	"sync"
)

func producer(ch chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 2; i++ {
		ch <- i
	}
	close(ch)
}

func main() {
	ch := make(chan int)
	var wg sync.WaitGroup
	for p := 0; p < 3; p++ {
		wg.Add(1)
		go producer(ch, &wg)
	}
	count := 0
	for range ch {
		count++
	}
	fmt.Println(count)
}
