//go:build ignore

// Question 35 (T13: defer in goroutines)
//
//  1. What does it print, and in what order? Is that order guaranteed?
//  2. Now swap the first two defer lines, so the goroutine begins with
//     defer fmt.Println("one") followed by defer close(done). Which lines
//     are guaranteed to print now, and which aren't? That version is
//     q35-swapped.go.
//
// Run:    go run q35.go
// Answer: ANSWERS.md, under Q35
package main

import "fmt"

func main() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer fmt.Println("one")
		defer fmt.Println("two")
		fmt.Println("three")
	}()
	<-done
	fmt.Println("four")
}
