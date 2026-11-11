package main

import (
	"fmt"
	"html/template"
	"net/http"
	"time"
)

type User struct {
	ID     int
	Name   string
	Active bool
}

func IsUserOdd(u *User) bool {
	return u.ID%2 != 0
}

func main() {
	tmplFuncs := template.FuncMap{
		"OddUser": IsUserOdd,
		"Time":    time.Now,
	}

	tmpl, err := template.New("").Funcs(tmplFuncs).ParseFiles("04_net2/01_template/3_func/func.html")
	if err != nil {
		panic(err)
	}

	users := []User{
		{1, "Anton", true},
		{2, "Nikita", false},
		{3, "Veronika", true},
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		err := tmpl.ExecuteTemplate(w, "func.html",
			struct {
				Users []User
			}{
				users,
			})
		if err != nil {
			panic(err)
		}
	})

	fmt.Println("starting server at :8080")
	errStart := http.ListenAndServe(":8080", nil)
	if errStart != nil {
		panic(errStart)
	}
}
