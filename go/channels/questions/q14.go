//go:build ignore

// Question 14 (T2: deadlock detection; T1: unbuffered send and receive)
//
// What happens when you run this? Be specific about what you'd see in the
// terminal.
//
// Run:    go run q14.go
// Answer: ANSWERS.md, under Q14
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)
	go func() {
		for {
			time.Sleep(time.Second)
		}
	}()
	ch <- 1
	fmt.Println("sent")
}
