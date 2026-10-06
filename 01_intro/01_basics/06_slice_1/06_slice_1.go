package main

import (
	"fmt"
)

func main() {
	// Создание слайса
	var buf0 []int             // len=0, cap=0
	buf1 := []int{}            // len=0, cap=0
	buf2 := []int{42}          // len=1, cap=1
	buf3 := make([]int, 0)     // len=0, cap=0
	buf4 := make([]int, 5)     // len=5, cap=5
	buf5 := make([]int, 5, 10) // len=5, cap=10

	println(buf0, buf1, buf2, buf3, buf4, buf5)

	// Обращение к элементу слайса

	// Ошибка при выполнении
	// panic: runtime error: index out of range
	// someOtherInt := buf2[1]

	fmt.Println(buf2[0])

	// Добавление элементов
	var buf []int            // len=0, cap=0
	buf = append(buf, 9, 10) // len=2, cap=2
	buf = append(buf, 12)    // len=3, cap=4
	fmt.Println(buf)

	buff := make([]int, 2, 5)
	fmt.Println(buff)
	buff2 := append(buff, 1, 2, 3)
	newBuff := buff2[:]
	newBuff[1] = 52
	newBuff = append(newBuff, 777)
	fmt.Println(buff, buff2, newBuff)

	// Добавление другого слайса
	otherBuf := make([]int, 3)     // [0,0,0]
	buf = append(buf, otherBuf...) // len=6, cap=8

	fmt.Println(buf, otherBuf)

	// Просмотр информации о слайсе
	var bufLen, bufCap int = len(buf), cap(buf)

	fmt.Println(bufLen, bufCap)
}
