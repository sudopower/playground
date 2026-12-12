//go:build ignore

// Question 11 (T10: nil channels in select; T8: goroutine scheduling)
//
// Same idea as Question 10, one step further.
//
// What does this print, and does it always print the same thing? Explain
// what the select is doing while it runs.
//
// Run:    go run q11.go
// Answer: ANSWERS.md, under Q11
package main

import "fmt"

func main() {
	var a chan int // nil
	b := make(chan int)
	go func() { b <- 7 }()
	select {
	case v := <-a:
		fmt.Println("a", v)
	case v := <-b:
		fmt.Println("b", v)
	}
}
