//go:build ignore

// Q36 (T13): What does this program print? Which parts of the output are guaranteed,
// and which can change from run to run? Can "main done" ever print before a "deferred" line?
//	answer: body0, deferred0, body10, deferred10, body20, deferred20, main done - all on new lines
//	the order of deferred and body is guranteed like in my answer but order between go routines is not ex - which deferred body combo will print first, also main done will always print at the end thats guranteed
//	prediction was wrong about deferred i value after run understood why outer value of i is used for deferred functions not inner values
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
