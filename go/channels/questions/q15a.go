//go:build ignore

// Question 15, part 1 (T1: unbuffered send and receive)
//
// This program is your own solution,
// ../buffered-vs-unbuffered/drain-with-done.go, with one change: in the
// goroutine, close(done) is replaced with done <- 1.
//
// Does the program still print all four values and exit cleanly? Why?
//
// Part 2 is q15b.go.
//
// Run:    go run q15a.go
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
	<-done

}
