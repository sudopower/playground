// ping pong between two goroutines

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
		fmt.Printf("player %s turn: %d\n",name, turn)
		table <- turn + 1
	}
}
