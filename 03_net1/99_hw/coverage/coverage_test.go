package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	serverUrl = "http://localhost:8080/"
)

// тут писать код тестов
func TestRequestSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer server.Close()

	client := SearchClient{"ABCDE", serverUrl}
	searchRequest := SearchRequest{
		Limit:  1,
		Offset: 1,
	}
	response, err := client.FindUsers(searchRequest)
	if err != nil {
		t.Errorf("unexpected error: %#v", err)
	}

	if err == nil && response == nil {
		t.Errorf("response is nil")
	}

	users := response.Users
	if users == nil || len(users) == 0 {
		t.Errorf("users response is empty")
	}
}
