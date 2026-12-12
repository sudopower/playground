//go:build ignore

// Question 17 (T3: close and range)
//
// What does this print, line by line? Give both the value and the bool on
// each line.
//
// Run:    go run q17.go
// Answer: ANSWERS.md, under Q17
package main

import "fmt"

func main() {
	ch := make(chan int, 2)
	ch <- 5
	close(ch)
	a, ok1 := <-ch
	b, ok2 := <-ch
	fmt.Println(a, ok1)
	fmt.Println(b, ok2)
}
