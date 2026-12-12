package main

import (
	"fmt"
	"time"
)

const TIMEOUT_MS = 60

func main() {
	fast := producer(5, 10*time.Millisecond)
	slow := producer(5, 25*time.Millisecond)
	timeout := time.After(TIMEOUT_MS * time.Millisecond)

	for fast != nil || slow != nil {
		select {
		case val, isOpen := <-fast:
			if !isOpen {
				fast = nil
				continue
			}
			fmt.Println("fast: ", val)
		case val, isOpen := <-slow:
			if !isOpen {
				slow = nil
				continue
			}
			fmt.Println("slow: ", val)
		case <-timeout:
			fmt.Println("timeout")
			return
		}
	}
	// prediction: order fast:0 slow:0 (order not guranteed) fast:1 fast:2 slow:1 fast:3 fast:4 slow:2 slow:3 slow:4
}

func producer(n int, delay time.Duration) <-chan int {
	result := make(chan int)
	go func() {
		for i := range n {
			result <- i
			time.Sleep(delay)
		}
		close(result)
	}()
	return result
}
