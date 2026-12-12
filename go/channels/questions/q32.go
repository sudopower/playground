//go:build ignore

// Question 32 (T12: exit races and WaitGroup)
//
// This time, unlike question 19, wg.Add(1) is in the right place, before
// the go statement.
//
//  1. What does it print, and how does the program end?
//  2. What is the bug?
//  3. What's the fix?
//
// Run:    go run q32.go
// Answer: ANSWERS.md, under Q32
package main

import (
	"fmt"
	"sync"
)

func worker(id int, wg sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("worker", id)
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker(i, wg)
	}
	wg.Wait()
	fmt.Println("all done")
}
