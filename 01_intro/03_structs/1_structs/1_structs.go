package main

import (
	"fmt"
)

type Person struct {
	Id      int
	Name    string
	Address string
}

func (p *Person) common() {
	fmt.Println("common logic")
}

type Account struct {
	Id      int
	Cleaner func(string) string
	Owner   Person
	Person
	Name string
}

func (a *Account) common() {
	fmt.Println("account logic")
}

type Book struct {
	name   string
	price  int
	author Person
}

var rapper struct {
	name  string
	album string
	money int
	int
}

func main() {
	// Полное объявление структуры
	var acc Account = Account{
		Id: 1,
		Person: Person{
			Name:    "Антон",
			Address: "Москва",
		},
		Name: "anton",
	}
	fmt.Println(acc)

	acc.Owner.common()
	acc.common()

	acc.Address = "spb"
	// Короткое объявление структуры
	acc.Owner = Person{2, "Chumakov Anton", "Moscow"}

	fmt.Println(acc)

	water := new(struct {
		name   string
		liquid int
	}{"gorji", 5})
	pepsi := struct {
	}{}

	fmt.Println(*water)
	fmt.Println(pepsi)

	someFunc()
	someAnonimFunc()
	fmt.Printf("%#v ", rapper)
}

func someAnonimFunc() any {
	fmt.Println(rapper.name)
	rapper.name = "50cent"
	rapper.album = "Reach or Die"
	rapper.money = 50
	rapper.int = 25
	return rapper
}

func someFunc() {
	var book Book = Book{
		name: "Евгений Онегин",
	}
	book.price = 5
	book.author = Person{1825, "Alex", "spb"}
	fmt.Println(book)
}
