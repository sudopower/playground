//go:build ignore

// Question 28, variant B: the producers are unchanged, but the closer
// goroutine is replaced with plain wg.Wait() then close(ch) in main, before
// the for range loop.
//
// Run:    go run q28-b.go
// Answer: ANSWERS.md, under Q28
package main

import (
	"fmt"
	"sync"
)

func producer(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 2; i++ {
		ch <- i
	}
}

func main() {
	ch := make(chan int)
	var wg sync.WaitGroup
	for p := 0; p < 3; p++ {
		wg.Add(1)
		go producer(ch, &wg)
	}
	wg.Wait()
	close(ch)
	count := 0
	for range ch {
		count++
	}
	fmt.Println(count)
}
