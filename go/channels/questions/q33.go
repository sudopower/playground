//go:build ignore

// Question 33 (T12: exit races and WaitGroup)
//
//  1. Which of A, B and C get printed? Say what's guaranteed about the
//     order.
//  2. How does the program end?
//
// Run:    go run q33.go
// Answer: ANSWERS.md, under Q33
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		fmt.Println("A")
	}()
	go func() {
		fmt.Println("B")
	}()
	wg.Wait()
	fmt.Println("C")
}
