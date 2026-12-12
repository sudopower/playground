//go:build ignore

// Question 21 (T1: unbuffered send and receive)
//
// What does this print, line by line, and how does the program end?
//
// Run:    go run q21.go
// Answer: ANSWERS.md, under Q21
package main

import "fmt"

func main() {
	var a chan int
	b := make(chan int)
	fmt.Println(a == nil, b == nil)
	go func() { b <- 1 }()
	fmt.Println(<-b)
	close(b)
	close(a)
	fmt.Println("end")
}
