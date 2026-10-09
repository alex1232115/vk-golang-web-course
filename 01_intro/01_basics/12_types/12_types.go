package main

import (
	"fmt"
)

// Объявление нового типа
type UserID int

// Temperature Объявление псевдонима (алиаса)
type Temperature = float32

type Leha = uint64

func main() {
	idx := 111111
	var uid UserID = 42

	// Даже если базовый тип одинаковый, разные типы несовместимы
	// cannot use idx (type int) as type UserID in assignment
	// uid := idx

	println(uid, idx)
	uid = UserID(idx)
	println(uid, idx)

	// ----------------------------------------------------------

	illManTemperature := float32(37.8)

	var manTemperature Temperature = 36.6 // Надо ли явно указывать тип, если Temperature будет алиасом на float64?

	println(manTemperature, illManTemperature)
	manTemperature = illManTemperature
	fmt.Println(manTemperature, illManTemperature)

	var lehich Leha = 1<<64 - 1
	fmt.Println(lehich)
}
