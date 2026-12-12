//go:build ignore

// Question 22 (T3: close and range; T4: close safety)
//
// What does this print, line by line, and how does the program end?
//
// Run:    go run q22.go
// Answer: ANSWERS.md, under Q22
package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	ch <- 1
	close(ch)
	v, ok := <-ch
	fmt.Println(v, ok)
	v, ok = <-ch
	fmt.Println(v, ok)
	for x := range ch {
		fmt.Println("range", x)
	}
	fmt.Println("after range")
	ch <- 2
	fmt.Println("end")
}
