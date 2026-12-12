//go:build ignore

// Question 12 (T8: goroutine scheduling)
//
// Two programs. For each, say what it prints and whether that output is
// guaranteed or depends on scheduling.
//
// This file is program B. Program A is q12a.go.
//
// Run:    go run q12b.go
// Answer: ANSWERS.md, under Q12
package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	go func() { ch <- 1 }()
	fmt.Println(len(ch))
}
