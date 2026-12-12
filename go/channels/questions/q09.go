//go:build ignore

// Question 9 (T8: goroutine scheduling)
//
// This is the whole program.
//
// What does it print when you run it, and why? If you think the answer
// isn't always the same, say what's most likely and what's possible.
//
// Run:    go run q09.go
// Answer: ANSWERS.md, under Q9
package main

import "fmt"

func main() {
	go fmt.Println("hello")
}
