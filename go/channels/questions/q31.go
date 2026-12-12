//go:build ignore

// Question 31 (T8: goroutine scheduling)
//
// For each order below, say whether the program could ever print it:
//
//  1. y1, y2, x1, x2, x3
//  2. x1, y1, x2, x3, y2
//  3. x2, x1, x3, y1, y2
//  4. x1, x2, x3, y1, y2
//  5. y2, y1, x1, x2, x3
//
// Then give the rule you used, in one sentence.
//
// Run:    go run q31.go
// Answer: ANSWERS.md, under Q31
package main

import "fmt"

func main() {
	ch := make(chan string)
	go func() {
		ch <- "x1"
		ch <- "x2"
		ch <- "x3"
	}()
	go func() {
		ch <- "y1"
		ch <- "y2"
	}()
	for i := 0; i < 5; i++ {
		fmt.Println(<-ch)
	}
}
