//go:build ignore

// Question 27 with one line added at the end of main: a 10 ms sleep, so the
// goroutines get time to run their sends after the channel has been closed.
//
// Run:    go run q27-sleep.go
// Answer: ANSWERS.md, under Q27
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int, 3)
	for i := 0; i < 3; i++ {
		go func() { ch <- i }()
	}
	close(ch)
	for v := range ch {
		fmt.Println(v)
	}
	time.Sleep(10 * time.Millisecond)
}
