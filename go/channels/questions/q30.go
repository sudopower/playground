//go:build ignore

// Question 30 (T10: nil channels in select)
//
//  1. Which lines does it print? Say what about the order is guaranteed and
//     what isn't.
//  2. Why does the loop end?
//  3. Delete the line a = nil and keep everything else. What happens when
//     you run it? That version, with some measuring code added, is
//     q30-counter.go.
//
// Run:    go run q30.go
// Answer: ANSWERS.md, under Q30
package main

import "fmt"

func main() {
	a := make(chan int)
	b := make(chan int)
	go func() { a <- 1; close(a) }()
	go func() { b <- 2; b <- 3; close(b) }()
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			fmt.Println("a", v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			fmt.Println("b", v)
		}
	}
	fmt.Println("done")
}
