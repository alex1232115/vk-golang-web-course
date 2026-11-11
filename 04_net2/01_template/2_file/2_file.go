package main

import (
	"fmt"
	"html/template"
	"net/http"
	// "text/template"
)

type User struct {
	ID     int
	Name   string
	Active bool
}

func main() {
	tmpl := template.Must(template.ParseFiles("04_net2/01_template/2_file/users.html"))

	users := []User{
		{1, "Anton", true},
		// xss
		{2, "John", false},
		{3, "Nikita", true},
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl.Execute(w,
			struct {
				Users []User
			}{
				users,
			})
	})

	fmt.Println("starting server at :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
