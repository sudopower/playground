//go:build ignore

// Question 25 (T8: goroutine scheduling)
//
//  1. What does it print?
//  2. What about the output is guaranteed, and what isn't?
//  3. Is the Sleep a proper way to wait for the goroutines? If not, what's
//     wrong with it?
//
// Run:    go run q25.go
// Answer: ANSWERS.md, under Q25
package main

import (
	"fmt"
	"time"
)

func main() {
	for i := 0; i < 3; i++ {
		go fmt.Println(i)
	}
	time.Sleep(100 * time.Millisecond)
}
