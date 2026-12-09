package main

import "fmt"

func main() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	fmt.Printf("len:%d cap:%d\n", len(ch), cap(ch))
	close(ch)
	fmt.Printf("len:%d cap:%d\n", len(ch), cap(ch))
	for v := range ch {
		fmt.Println(v)
	}

}
