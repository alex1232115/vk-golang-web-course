package main

import (
	"encoding/json"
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

func handle(w http.ResponseWriter, _ *http.Request) {
	result := ""
	for i := 0; i < 100; i++ {
		currPost := &Post{ID: i, Text: "new post", Time: time.Now()}
		jsonRaw, err := json.Marshal(currPost)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		result += string(jsonRaw)
	}
	time.Sleep(3 * time.Millisecond)
	if _, err := w.Write([]byte(result)); err != nil {
		log.Print(err)
	}
}

func main() {
	http.HandleFunc("/", handle)

	log.Println("starting server at http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}

/*

go build -o tracing_bin tracing.go && ./tracing_bin

ab -t 300 -n 10000000 -c 10 http://127.0.0.1:8080/

curl http://localhost:8080/debug/pprof/trace?seconds=10 -o trace.out

go tool trace -http "0.0.0.0:8081" tracing_bin trace.out


*/
