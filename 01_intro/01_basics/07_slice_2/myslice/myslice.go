package main

import "fmt"

func main() {
	array := [6]int{1, 2, 3, 4, 5, 6}
	slice := array[1:5]
	fmt.Println("Дано:", array)
	fmt.Println(slice, len(slice), cap(slice))
	slice = append(slice, 100)
	fmt.Println(slice)
	fmt.Println(array)

	//delete
	removeIndex := 2
	slice = append(slice[:removeIndex], slice[removeIndex+1:]...)
	fmt.Println(slice)
}
