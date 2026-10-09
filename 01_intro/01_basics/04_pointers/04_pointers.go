package main

import "fmt"

func main() {
	a := 2
	b := &a // Взятие адреса переменной a
	*b = 3  // a = 3
	c := &a // Получение нового указателя на переменную a

	// Создание указателя на переменную типа int
	// Инициализировано значением по-умолчанию
	d := new(int)
	*d = 12
	*c = *d // c = 12 -> a = 12
	*d = 13 // c и a не изменились

	c = d   // Теперь переменная c указывает туда же, куда и переменная d
	*c = 14 // с = 14 -> d = 14, a = 12

	var fl float32 = 25.5
	var f *float32 = &fl
	fmt.Println("float:", f)

	var g = new(int)
	var pf *float64
	fmt.Println(g, pf)

	var p *int = g
	*p = 5
	val := *p
	*p = 7

	l := &p

	fmt.Println(g, *g)
	fmt.Println(p, *p)
	fmt.Println(l, *l, **l)
	fmt.Println(val)
}
