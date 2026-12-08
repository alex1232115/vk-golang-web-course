package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID       int `json:"user_id,omitempty,string"`
	Username string
	Address  string `json:",omitempty"`
	Company  string `json:"-"`
}

func main() {
	u := &User{
		ID:       1,
		Username: "rvasily",
		Address:  "",
		Company:  "Example Inc.",
	}
	result, err := json.Marshal(u)
	if err != nil {
		panic(err)
	}
	fmt.Printf("json string: %s\n", result)
}
