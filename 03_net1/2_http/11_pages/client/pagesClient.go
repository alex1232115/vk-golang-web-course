package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	client := &http.Client{}
	request, err := http.NewRequest("GET", "http://localhost:8080/page", nil)

	do, err := client.Do(request)

	if err != nil {
		fmt.Println(err)
		return
	}
	defer do.Body.Close()
	io.Copy(os.Stdout, do.Body)
}
