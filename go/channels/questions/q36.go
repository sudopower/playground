//go:build ignore

// Q36 (T13): What does this program print? Which parts of the output are guaranteed,
// and which can change from run to run? Can "main done" ever print before a "deferred" line?
//
// Run: go run q36.go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer fmt.Println("deferred", i)
			i *= 10
			fmt.Println("body", i)
		}()
	}
	wg.Wait()
	fmt.Println("main done")
}
