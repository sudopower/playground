// start a 1000 goroutines that send back their ID(do some work) and end properly
package main

import (
	"fmt"
)

const WORKERS = 1000

func main(){
	
	
	/* insight
	1. btw a nil channel is useful too in some cases like a custom login buffer ex - allow a producer to send witrhout blocking and set it to nil in reciever after reading all the values, do somethign with them, until then setting it to nil allows reciever to not block since the select is not recieving anything when the channel is set to nil, but the nil channel should bne a new channel used which is conditionally set to this the incoming channel nilChan = inputChan based on the buffer condition
	*/

	pipe := make(chan int)
	for idx:= range WORKERS{	
		go func(){
			pipe<-idx
		}()
	}

	counter:=WORKERS
	for counter>0{
		fmt.Println(<-pipe)
		counter--
	} 

}
