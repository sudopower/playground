//go:build ignore

// Question 35, part 2: the first two defers are swapped, so the close runs
// before "one" is printed.
//
// "slow" gives the last deferred call 1 ms of work. That shows what happens
// when the goroutine has not finished by the time main is released.
//
// Run:    go run q35-swapped.go
// Slow:   go run q35-swapped.go slow
// Answer: ANSWERS.md, under Q35
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	slow := len(os.Args) > 1 && os.Args[1] == "slow"
	done := make(chan struct{})
	go func() {
		defer func() {
			if slow {
				time.Sleep(time.Millisecond)
			}
			fmt.Println("one")
		}()
		defer close(done)
		defer fmt.Println("two")
		fmt.Println("three")
	}()
	<-done
	fmt.Println("four")
}
