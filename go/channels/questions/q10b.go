//go:build ignore

// Question 10 (T10: nil channels in select)
//
// Part 2 of the question in q10a.go: the default case (both of its lines)
// is deleted. What happens when you run it?
//
// Run:    go run q10b.go
// Answer: ANSWERS.md, under Q10
package main

import "fmt"

func main() {
	var ch chan int
	select {
	case v := <-ch:
		fmt.Println("got", v)
	}
}
