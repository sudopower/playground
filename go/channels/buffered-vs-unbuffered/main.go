// Challenge: buffered vs unbuffered channels
//
// Part 1 - PREDICT, then run. Write your prediction in a comment BEFORE uncommenting.
//   a) ch := make(chan int, 1); ch <- 1; fmt.Println(<-ch)          // all in main, no goroutine
//	answer: 1, clean exit
//   b) ch := make(chan int, 1); ch <- 1; ch <- 2; fmt.Println(<-ch)
//	answer: deadlock prgram exit with an error, 1 is not printed
//   c) ch := make(chan int, 3); ch <- 1; ch <- 2; close(ch); for v := range ch { fmt.Println(v) }
//      -> what are len(ch) and cap(ch) right after the two sends? after close?
//	answer: after sends: len=2 cap=3. after close: len=cap=0
//	correction: after close channel buffer still remains so len and cap stay the same
//	
// Part 2 - OBSERVE the handoff.
//   A producer goroutine sends 0..4 and prints "sent i" (with time since start) after each send.
//   The consumer (main) does time.Sleep(200ms) before each receive and prints "recv i".
//   Run it with an unbuffered channel, then with make(chan int, 3).
//   -> Explain the difference in when "sent" lines appear. When does the buffered producer finally block?
//	answer: the difference in sent lines is in unbuffered channel the producer was blocked each time a value was sent for 200ms until the reciever slept and printed the value, hence it was ordered and each send recieve took around 200ms each, whereas in buffered channel the producer could keep sending until the buffer was full which is at 3 values and then was finally blocked, whats interesting is since the main routine is executing the first value was almost always read before the buffer was full hence it appears the buffer was finally blocked at cap+1 not cap but I think this is guranteed inthis program but not generally if there was other blocking work in main before it starting reafing the channel
//
// Part 3 - BUILD a limiter (buffered channel as a semaphore).
//   Start 20 goroutines that each "work" for 100ms (time.Sleep) and print their id.
//   Use a buffered channel `sem := make(chan struct{}, 4)` so at most 4 run at once.
//   Wait for all of them to finish WITHOUT counting receives like in start-1k-print-end
//   (hint: sync.WaitGroup). Total runtime should be about 500ms. Why?
//	answer: runtime in this case is dependent on a: no of slots in semaphore, b: no of goroutines and c: sleep duration b/a * c
//
// Bonus: in start-1k-print-end, what changes if pipe := make(chan int, WORKERS)?
//   Does output order change? Does anything get faster? When would the unbuffered version be the better choice?
//	answer: yes, all go routines get scheduled almost instantly without anything blocking one to finish since a buffered channel allows the goroutines to run and finish without waiting for a reciever to read, but order isnt guranteed, and all the work load gets piled up, hence unbuffered channel would be more useful if we need a synchronous predictable workload
package main

import (
	"fmt"
	"time"
	"sync"
)

func main() {
	fmt.Println("start")
	sem := make(chan struct{},4)
	now := time.Now()
	var wg sync.WaitGroup
	for idx := range 20{
		sem <- struct{}{}
		wg.Add(1)
		go func(){
			defer wg.Done()
			defer func(){<-sem}()
			time.Sleep(100 * time.Millisecond)
			fmt.Println(idx)
		}()

	}

	wg.Wait()
	fmt.Println(time.Since(now))
}
