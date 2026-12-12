//go:build ignore

// Question 13 (T5: tracing values)
//
// This is your own ping-pong/main.go with only maxTurns changed, from 4
// to 5.
//
//  1. How many values travel through table in total?
//  2. Which player prints turn 5?
//  3. Which player calls close(table), and on which value?
//
// A normal run does not show who closes the channel. q13-closer.go is the
// same program with one added line that prints it.
//
// Run:    go run q13.go
// Answer: ANSWERS.md, under Q13
package main

import (
	"fmt"
)

const maxTurns = 5

func main() {

	table := make(chan int)
	go player("a", table)
	table <- 1
	player("b", table)
}

func player(name string, table chan int) {
	for turn := range table {
		if turn > maxTurns {
			close(table)
			return
		}
		fmt.Printf("player %s turn: %d\n", name, turn)
		table <- turn + 1
	}
}
