//go:build ignore

// Question 29 (T4: close safety)
//
// Fill in the nine cells. For each, say what happens: blocks, panics, or
// succeeds, with any detail that matters.
//
//	Operation   Nil channel   Open channel, nobody   Closed channel
//	                          on the other side
//	Send        ?             ?                      ?
//	Receive     ?             ?                      ?
//	Close       ?             ?                      ?
//
// Assume the open channel is unbuffered, and the closed channel has nothing
// left in its buffer.
//
// This program runs two of the nine cells: a send on a nil channel
// ("nilsend") and a second close of a closed channel ("doubleclose"). It
// needs one of those two arguments.
//
// Run:    go run q29.go nilsend
// Run:    go run q29.go doubleclose
// Answer: ANSWERS.md, under Q29
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run q29.go nilsend|doubleclose")
		return
	}
	switch os.Args[1] {
	case "nilsend":
		var ch chan int
		ch <- 1
	case "doubleclose":
		ch := make(chan int)
		close(ch)
		close(ch)
	}
	fmt.Println("end")
}
