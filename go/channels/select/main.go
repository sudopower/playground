// Challenge: select - waiting on several channels at once
//
// Part 1 - PREDICT, then run.
//   a) a := make(chan int); b := make(chan int)
//      go func(){ time.Sleep(50*time.Millisecond); a <- 1 }()
//      go func(){ time.Sleep(10*time.Millisecond); b <- 2 }()
//      select { case v := <-a: fmt.Println("a", v); case v := <-b: fmt.Println("b", v) }
//      -> what prints? what happens to the goroutine sending on a?
//	answer: 2, the main program does not wait for the goroutine sending on a, it may be blocked on sending but program finishes
//   b) ch := make(chan int, 1); ch <- 1
//      select { case v := <-ch: fmt.Println("got", v); default: fmt.Println("empty") }
//      -> and if you remove the `ch <- 1`?
//	answer: got 1 and if sending 1 to channel is removed then empty is printed and program finishes in both cases
//   c) a and b are both buffered with one value already in each, and select has a case for each.
//      Run it 10 times in a loop and count which case wins. Predict the split first.
//	answer: any of them could win since select chooses randomly when both cases are ready
//   d) select {}  // with nothing else running. What happens?
//	answer: error/deadlock since no case will ever be ready 
//
// Part 2 - TIMEOUT.
//   Write slowCall() that returns a channel and sends a result after a random 0-300ms.
//   In main, wait for the result but give up after 150ms using time.After, printing "timeout".
//   Run it a few times. Then: if it times out, is the goroutine inside slowCall leaked? Fix it.
//
// Part 3 - DONE CHANNEL / FAN-IN.
//   Two producers send "fast" every 50ms and "slow" every 200ms on their own channels, forever.
//   One loop in main uses select to print whatever arrives from either.
//   After 1s, main closes a `done` channel; both producers must notice it and return,
//   and main waits for them to exit (WaitGroup) before printing "clean shutdown".
//
// Bonus - the nil channel trick (from your notes in start-1k-print-end!).
//   Two producers each send 3 values, then close their channel.
//   Merge them in one select loop that ends only when BOTH are closed.
//   Without the trick, a closed channel keeps winning select with zero values - see it happen first.
//   Then fix it by setting a channel variable to nil once it's closed.
package main

import (
	"fmt"
)

func main() {
	fmt.Println("start")
	// your code here
}
