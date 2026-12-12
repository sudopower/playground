//go:build ignore

// Question 34 with 1 ms of work after the close. That shows what happens
// when the goroutine has not finished by the time main is released.
//
// Run:    go run q34-slow.go
// Answer: ANSWERS.md, under Q34
package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan struct{})
	go func() {
		defer fmt.Println("cleanup")
		fmt.Println("working")
		close(done)
		time.Sleep(time.Millisecond)
		fmt.Println("after close")
	}()
	<-done
	fmt.Println("main exits")
}
