//go:build ignore

// Question 16 (T3: close and range)
//
// What does this print, line by line?
//
// Run:    go run q16.go
// Answer: ANSWERS.md, under Q16
package main

import "fmt"

func main() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)
	for v := range ch {
		fmt.Println(v)
	}
	v, ok := <-ch
	fmt.Println(v, ok)
}
