package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	//defer func

	var wg sync.WaitGroup
	wg.Add(2) // в группе две горутины
	work := func(id int) {
		fmt.Printf("Горутина %d начала выполнение \n", id)
		time.Sleep(2 * time.Second)
		fmt.Printf("Горутина %d завершила выполнение \n", id)
		wg.Done() // сигнализируем, что горутина завершила работу
	}

	// вызываем горутины
	go work(1)

	wg.Wait() // ожидаем завершения обоих горутин
	fmt.Println("Горутины завершили выполнение")
}
