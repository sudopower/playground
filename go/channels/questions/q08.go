//go:build ignore

// Question 8 (T7: buffered capacity)
//
// This one is standalone, with no goroutines other than main.
//
// What does it print, and how does the program end?
//
// Run:    go run q08.go
// Answer: ANSWERS.md, under Q8
package main

import "fmt"

func main() {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	fmt.Println("A")
	ch <- 3
	fmt.Println("B")
}
