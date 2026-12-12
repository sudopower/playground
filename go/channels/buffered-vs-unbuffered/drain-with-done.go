package main

import (
	"fmt"
)

func main() {
	ch := make(chan int, 3)
	done := make(chan int)
	ch <- 1
	ch <- 2
	ch <- 3
	go func() {
		for val := range ch {
			fmt.Println("val: ", val)
		}
		close(done)
	}()

	ch <- 4
	close(ch)
	<-done

}
