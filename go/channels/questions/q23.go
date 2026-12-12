//go:build ignore

// Question 23 (T5: tracing values)
//
//  1. What does it print?
//  2. Is that output guaranteed, or does it depend on scheduling? Why?
//  3. Two channels get closed. Which is closed first, and what does each
//     close cause to happen?
//
// Run:    go run q23.go
// Answer: ANSWERS.md, under Q23
package main

import "fmt"

func main() {
	in := make(chan int)
	out := make(chan int)
	go func() {
		for v := range in {
			out <- v * 2
		}
		close(out)
	}()
	go func() {
		for i := 1; i <= 3; i++ {
			in <- i
		}
		close(in)
	}()
	sum := 0
	for v := range out {
		sum += v
	}
	fmt.Println(sum)
}
