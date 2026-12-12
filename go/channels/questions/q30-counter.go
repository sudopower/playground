//go:build ignore

// Question 30, part 3: the line a = nil is removed.
//
// A watchdog stops the program after 2 seconds and reports how often the
// loop ran. Three things are added to make that work:
//
//  1. The counter: spins.Add(1) runs at the top of every trip round the
//     loop.
//  2. The timer: time.AfterFunc(2*time.Second, f) runs f in its own
//     goroutine 2 seconds later. It does not block main, so the loop keeps
//     going in the meantime.
//  3. The stop: os.Exit(3) ends the whole process at once, from any
//     goroutine. Exit status 3 tells "the timer stopped it" apart from a
//     normal finish, which exits with status 0.
//
// The counter is an atomic.Int64 and not a plain int because two goroutines
// touch it: main writes it and the timer's goroutine reads it. With a plain
// int that is a data race, which go run -race would report.
//
// Run:    go run q30-counter.go
// Answer: ANSWERS.md, under Q30
package main

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

func main() {
	a := make(chan int)
	b := make(chan int)
	go func() { a <- 1; close(a) }()
	go func() { b <- 2; b <- 3; close(b) }()
	var spins atomic.Int64
	time.AfterFunc(2*time.Second, func() {
		fmt.Println("watchdog: still looping after 2s, loop iterations:", spins.Load())
		os.Exit(3)
	})
	for a != nil || b != nil {
		spins.Add(1)
		select {
		case v, ok := <-a:
			if !ok {
				continue
			}
			fmt.Println("a", v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			fmt.Println("b", v)
		}
	}
	fmt.Println("done")
}
