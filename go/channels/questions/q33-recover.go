//go:build ignore

// Question 33, part 2: a closer look at the way that program ends. This
// program fails in one of two ways, chosen by an argument, so the two can
// be compared: does recover catch the failure, and does the deferred
// function run? It needs one of the two arguments.
//
//  1. deadlock: main blocks forever on a receive.
//  2. panic: main sends on a closed channel.
//
// Run:    go run q33-recover.go deadlock
// Run:    go run q33-recover.go panic
// Answer: ANSWERS.md, under Q33
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run q33-recover.go deadlock|panic")
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered:", r)
		}
		fmt.Println("deferred function ran")
	}()
	ch := make(chan int)
	switch os.Args[1] {
	case "deadlock":
		<-ch
	case "panic":
		close(ch)
		ch <- 1
	}
}
