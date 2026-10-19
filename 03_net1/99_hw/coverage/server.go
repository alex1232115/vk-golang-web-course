package main

import (
	"fmt"
	"net/http"
)

var (
	AccessToken string
	port        int32
)

// SearchServer Тут писать SearchServer
func SearchServer(w http.ResponseWriter, r *http.Request) {
	accessToken := r.Header.Get("AccessToken")
	if accessToken != AccessToken {
		fmt.Println("Access token is invalid")
		return
	}
}

func LaunchServer() {
	http.HandleFunc("/", SearchServer)
	err := http.ListenAndServe(":"+string(port), nil)
	if err != nil {
		fmt.Printf("server launching is error %#v\n", err)
		return
	}
}
