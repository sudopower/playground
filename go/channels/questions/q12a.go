//go:build ignore

// Question 12 (T8: goroutine scheduling)
//
// Two programs. For each, say what it prints and whether that output is
// guaranteed or depends on scheduling.
//
// This file is program A. Program B is q12b.go.
//
// Run:    go run q12a.go
// Answer: ANSWERS.md, under Q12
package main

import "fmt"

func main() {
	ch := make(chan int)
	go func() { ch <- 1 }()
	fmt.Println(<-ch)
}
