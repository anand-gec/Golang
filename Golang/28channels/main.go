package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Channels in golang- vikashi.in")

	myCh := make(chan int, 5)
	wg := &sync.WaitGroup{}


	// fmt.Println(<-myCh)
	// myCh <- 5
	wg.Add(2)
	// receive only
	go func(ch chan<- int, wg *sync.WaitGroup){
		val, isChanneOpen := <-myCh

		fmt.Println(isChanneOpen)
		fmt.Println(val)


		// fmt.Println(<- myCh)    //listner
		// fmt.Println(<- myCh)
		wg.Done()
	}(myCh, wg)
		// send only
	go func(ch <-chan int, wg *sync.WaitGroup){
		myCh <- 0     //consuming value
		close(myCh)
		// myCh <- 6
		wg.Done()
	}(myCh, wg)

	wg.Wait()
}