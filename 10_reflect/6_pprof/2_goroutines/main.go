package main

import (
	"log"
	"net/http"
	_ "net/http/pprof"
	"time"
)

type Post struct {
	ID       int
	Text     string
	Author   string
	Comments int
	Time     time.Time
}

func getPost(out chan []Post) {
	posts := []Post{}
	for i := 1; i < 10; i++ {
		post := Post{ID: 1, Text: "text"}
		posts = append(posts, post)
	}
	out <- posts
}

// handleLeak deliberately leaves a sender blocked to demonstrate goroutine profiles.
func handleLeak(w http.ResponseWriter, _ *http.Request) {
	res := make(chan []Post)
	go getPost(res)
	w.WriteHeader(http.StatusAccepted)
}

func main() {
	http.HandleFunc("/", handleLeak)

	log.Println("starting intentionally leaky server at http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}

/*

go build -o pprof_2 pprof_2.go && ./pprof_2

ab -n 1000 -c 10 http://127.0.0.1:8080/

curl http://localhost:8080/debug/pprof/goroutine?debug=2 -o goroutines.txt

*/
