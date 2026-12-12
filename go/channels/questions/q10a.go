//go:build ignore

// Question 10 (T10: nil channels in select)
//
//  1. What does this print, and why?
//  2. Now delete the default case (both of its lines). What happens when
//     you run it? That version is q10b.go.
//
// Run:    go run q10a.go
// Answer: ANSWERS.md, under Q10
package main

import "fmt"

func main() {
	var ch chan int
	select {
	case v := <-ch:
		fmt.Println("got", v)
	default:
		fmt.Println("nothing")
	}
}
