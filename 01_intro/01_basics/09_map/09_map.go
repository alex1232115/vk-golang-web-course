package main

import "fmt"

func main() {
	// Инициализация при создании
	var user map[string]string = map[string]string{
		"name":     "Anton",
		"lastName": "Сhumakov",
	}

	// Создание сразу с нужной ёмкостью
	profile := make(map[string]string, 10)
	fmt.Printf("%#v\n", profile)

	// Количество элементов
	mapLength := len(user)

	fmt.Printf("%d %+v\n", mapLength, profile)

	// Если ключа нет - вернёт значение по умолчанию для типа
	mName := user["middleName"]
	fmt.Println("mName:", mName)

	// Проверка на существование ключа
	mName, mNameExist := user["middleName"]
	fmt.Println("mName:", mName, "mNameExist:", mNameExist)

	// Пустая переменная - только проверяем что ключ есть
	_, mNameExist2 := user["middleName"]
	fmt.Println("mNameExist2", mNameExist2)

	fmt.Printf("%#v\n", user)
	// Удаление ключа
	delete(user, "lastName")
	fmt.Printf("%#v\n", user)

	people := map[string]int{
		"Tom":   1,
		"Bob":   2,
		"Sam":   4,
		"Alice": 8,
	}
	for key, value := range people {
		fmt.Println(key, value)
	}

	someMap := map[int]map[string]int{}
	someMap[5] = map[string]int{"leha": 52}
	fmt.Println(someMap)
}
