//go:build ignore

// Question 32, part 3: the same program rewritten with WaitGroup.Go, which
// needs Go 1.25 or newer. The worker function is gone and its body is
// passed to wg.Go.
//
// Run:    go run q32-wggo.go
// Answer: ANSWERS.md, under Q32
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Go(func() {
			fmt.Println("worker", i)
		})
	}
	wg.Wait()
	fmt.Println("all done")
}
