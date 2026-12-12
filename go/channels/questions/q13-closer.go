//go:build ignore

// Question 13, part 3: the same program as q13.go with one added line, the
// Println just before close(table). It prints which player closes the
// channel and on which value, which a run of q13.go does not show.
//
// Run:    go run q13-closer.go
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
			fmt.Println("closed by", name, "on value", turn)
			close(table)
			return
		}
		fmt.Printf("player %s turn: %d\n", name, turn)
		table <- turn + 1
	}
}
