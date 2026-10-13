package main

import (
	"fmt"
	"sync"
)

func main() {
	group := &sync.WaitGroup{}
	group.Add(2)
	ch := make(chan int)

	go func(in chan<- int) {
		defer group.Done()
		in <- 25
	}(ch)

	go func(out <-chan int) {
		defer group.Done()
		fmt.Println(<-out)
	}(ch)
	group.Wait()
	fmt.Println("Finished work")
}

func blockingChan() {
	intCh := make(chan int)
	intCh <- 10 // функция main блокируется
	fmt.Println(<-intCh)
}
