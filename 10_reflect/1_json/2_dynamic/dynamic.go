package main

import (
	"encoding/json"
	"fmt"
)

const jsonStr = `[
	{"id": 17, "username": "iivan", "phone": 0},
	{"id": "17", "address": "none", "company": "Mail.ru"}
]`

func main() {
	data := []byte(jsonStr)

	var user1 any
	if err := json.Unmarshal(data, &user1); err != nil {
		panic(err)
	}
	fmt.Printf("unpacked in empty interface:\n%#v\n\n", user1)

	user2 := map[string]any{
		"id":       42,
		"username": "rvasily",
	}
	result, err := json.Marshal(user2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("json string from map:\n %s\n", result)
}
