//go:build ignore

// Question 26 (T8: goroutine scheduling)
//
//  1. What does it print?
//  2. What about the output is guaranteed, and what isn't? Give a reason for
//     each.
//
// Run:    go run q26.go
// Answer: ANSWERS.md, under Q26
package main

import "fmt"

func main() {
	ch := make(chan int)
	for i := 0; i < 3; i++ {
		go func() { ch <- i }()
	}
	for i := 0; i < 3; i++ {
		fmt.Println(<-ch)
	}
}
