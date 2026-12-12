//go:build ignore

// Question 15, part 2 (T12: exit races and WaitGroup)
//
// This program is your own solution,
// ../buffered-vs-unbuffered/drain-with-done.go, with two changes. The first
// is the change from part 1 (q15a.go): in the goroutine, close(done) is
// replaced with done <- 1. The second: the <-done at the end of main is
// deleted.
//
// What can the program print now? If it isn't always the same, say what the
// possibilities are.
//
// Run:    go run q15b.go
// Answer: ANSWERS.md, under Q15
package main

import (
	"fmt"
)

func main() {
	ch := make(chan int, 3)
	done := make(chan int)
	ch <- 1
	ch <- 2
	ch <- 3
	go func() {
		for val := range ch {
			fmt.Println("val: ", val)
		}
		done <- 1
	}()

	ch <- 4
	close(ch)

}
