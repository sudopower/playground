//go:build ignore

// Question 24 (T6: buffered vs unbuffered)
//
// Take the program from question 23 (q23.go) and make both channels
// buffered, with capacity 10. Nothing else changes. This file is that
// version.
//
//  1. Does it still print 12, and is that still guaranteed?
//  2. In question 5, adding a buffer to ping-pong changed the output.
//     Explain why buffering does or doesn't change the output here.
//  3. Name one thing about how the program runs that is different now, even
//     if the output isn't.
//
// Run:    go run q24.go
// Answer: ANSWERS.md, under Q24
package main

import "fmt"

func main() {
	in := make(chan int, 10)
	out := make(chan int, 10)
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
