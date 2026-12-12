//go:build ignore

// Question 34 (T12: exit races and WaitGroup)
//
// There are four lines that could print: working, after close, cleanup and
// main exits.
//
//  1. Which of the four are guaranteed to print, and which are not? Give
//     the reason for each.
//  2. Change the goroutine so that all four are guaranteed. Keep the
//     deferred print.
//
// Answer part 1 from what the language guarantees, not from what you think
// would usually happen.
//
// Run:    go run q34.go
// Answer: ANSWERS.md, under Q34
package main

import "fmt"

func main() {
	done := make(chan struct{})
	go func() {
		defer fmt.Println("cleanup")
		fmt.Println("working")
		close(done)
		fmt.Println("after close")
	}()
	<-done
	fmt.Println("main exits")
}
