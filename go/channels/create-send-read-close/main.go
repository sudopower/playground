// Create a channel, send data to it, read data from it and close it
package main

import (
	"fmt"
)

func main(){
	// declare a new channel of type int
	
	/*
	var pipe chan int;
	<-pipe
	// fatal err: all goroutines asleep / deadlock
	likely because it's a nil and hence can have no listener or cannot write to it
	*/

	/*
	pipe := make(chan int)
	pipe<-1
	// fatal err: deadlock again coz we write but its unbuffered and no ones listening so value stays there ? with no one waiting to recv it or maybe it needed to close
	*/

	/*
	pipe := make(chan int)
	pipe<-1
	close(pipe)
	// fatal err again, so close was not the issue likely no one listening data sitting in without anyone to read
	*/


	/*
	pipe := make(chan int)
	pipe<-1
	fmt.Println(<-pipe)
	close(pipe)
	// deadlock again, likely because when writing that 1 no ones listening, lets try printing something after it to see if it gets executed ?
	*/
	
	
	pipe := make(chan int)	
	fmt.Println("reached here 0")
	go func(){pipe<-1}()
	fmt.Println("reached here")
	fmt.Println(<-pipe)
	//close(pipe)
	/* summary: There needs to be a reader and writer existing, the main thread created the reader when the goroutine was writing hence it was a valid state and the 1 that was written could be printed
	
	notes:
	1. with none reading 2nd statement never gets printed altho 1st one does since the channel write is blocking
	2. the program exists without closing the channel so it seems its optional, because closing is for explicit signalling from sender that no more sending, and in some loops where another routine or main proghram needs to keep reading until all seding is complete its a way for sending to end the loop
	3. a separate done channel is ususally used too, this is for stopping work, cotext cancellation and acts like a end all work switch additional to checking on the main channel if its closed etc  
	*/ 
}

