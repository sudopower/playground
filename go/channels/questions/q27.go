//go:build ignore

// Question 27 (T8: goroutine scheduling; T4: close safety)
//
// The only changes from question 26 (q26.go) are that the channel is
// buffered, main closes it right after starting the goroutines, and main
// uses range.
//
//  1. What is the most likely outcome when you run it? Give the output and
//     how it exits.
//  2. What other outcome is possible, and what would have to happen for you
//     to see it?
//
// Run:    go run q27.go
// Answer: ANSWERS.md, under Q27
package main

import "fmt"

func main() {
	ch := make(chan int, 3)
	for i := 0; i < 3; i++ {
		go func() { ch <- i }()
	}
	close(ch)
	for v := range ch {
		fmt.Println(v)
	}
}
