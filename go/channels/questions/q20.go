//go:build ignore

// Question 20 (T7: buffered capacity)
//
// Predict the two numbers printed at each of the six points.
//
// Run:    go run q20.go
// Answer: ANSWERS.md, under Q20
package main

import "fmt"

func main() {
	ch := make(chan int, 3)
	fmt.Println("A:", len(ch), cap(ch))
	ch <- 1
	ch <- 2
	fmt.Println("B:", len(ch), cap(ch))
	<-ch
	fmt.Println("C:", len(ch), cap(ch))
	close(ch)
	fmt.Println("D:", len(ch), cap(ch))
	<-ch
	<-ch
	fmt.Println("E:", len(ch), cap(ch))
	u := make(chan int)
	fmt.Println("F:", len(u), cap(u))
}
