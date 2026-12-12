//go:build ignore

// Question 19 (T12: exit races and WaitGroup)
//
// The intent is to print three "worker" lines and then "all done".
//
//  1. What does it most likely print when you run it?
//  2. What is the bug?
//  3. What's the one-line fix?
//
// Run:    go run q19.go
// Answer: ANSWERS.md, under Q19
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		go func() {
			wg.Add(1)
			defer wg.Done()
			fmt.Println("worker", i)
		}()
	}
	wg.Wait()
	fmt.Println("all done")
}
