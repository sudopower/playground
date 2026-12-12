//go:build ignore

// Question 18 (T3: close and range)
//
// What does this print, line by line?
//
// Run:    go run q18.go
// Answer: ANSWERS.md, under Q18
package main

import "fmt"

func main() {
	ch := make(chan int, 2)
	ch <- 0
	ch <- 0
	close(ch)
	for i := 0; i < 3; i++ {
		v, ok := <-ch
		fmt.Println(v, ok)
	}
}
