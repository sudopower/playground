//go:build ignore

// Question 28 (T4: close safety)
//
// This is the standard pattern for several senders sharing one channel.
//
//  1. What does it print?
//  2. Variant A: delete the closer goroutine, and have each producer call
//     close(ch) after its loop. What goes wrong? That version is q28-a.go.
//  3. Variant B: keep the producers as they are, but replace the closer
//     goroutine with plain wg.Wait() then close(ch) in main, before the
//     for range loop. What goes wrong? That version is q28-b.go.
//
// Run:    go run q28.go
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
	go func() {
		wg.Wait()
		close(ch)
	}()
	count := 0
	for range ch {
		count++
	}
	fmt.Println(count)
}
