package main

import (
	"embed"
	"fmt"
	"net/http"
)

// http://localhost:8080/data/img/gopher.png

var staticFiles embed.FS

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`
		Hello World! <br />
		<img src="/data/img/gopher.png" />
	`))
}

// run only from terminal in the same directory as "static"
func main() {
	http.HandleFunc("/", handler)

	fs := http.FileServerFS(staticFiles)
	http.Handle("/data/", http.StripPrefix("/", fs))

	fmt.Println("starting server at :8080")
	http.ListenAndServe(":8080", nil)
}
