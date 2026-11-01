package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

type TestCase struct {
	Request     SearchRequest
	AccessToken string
	IsError     bool
	Response    ExpectedResponse
}

type ExpectedResponse struct {
	Users []User
	Err   string
}

// тут писать код тестов
func TestRequestSuccess(t *testing.T) {
	cases := []TestCase{
		{
			Request:     SearchRequest{},
			AccessToken: "invalid",
			Response: ExpectedResponse{
				Err: "bad AccessToken",
			},
			IsError: true,
		},
		{
			Request: SearchRequest{
				Limit:      30,
				OrderBy:    OrderByAsc,
				Query:      "Boyd Wolf",
				OrderField: "Id",
			},
			AccessToken: "password",
			Response: ExpectedResponse{
				Users: []User{
					{
						0,
						"Boyd Wolf",
						22,
						"Nulla cillum enim voluptate consequat laborum esse excepteur occaecat commodo nostrud excepteur ut cupidatat. Occaecat minim incididunt ut proident ad sint nostrud ad laborum sint pariatur. Ut nulla commodo dolore officia. Consequat anim eiusmod amet commodo eiusmod deserunt culpa. Ea sit dolore nostrud cillum proident nisi mollit est Lorem pariatur. Lorem aute officia deserunt dolor nisi aliqua consequat nulla nostrud ipsum irure id deserunt dolore. Minim reprehenderit nulla exercitation labore ipsum.\n",
						"male",
					},
				},
			},
		},
		{
			Request: SearchRequest{
				Limit: -25,
			},
			IsError: true,
			Response: ExpectedResponse{
				Err: "limit must be > 0",
			},
		},
		{
			Request: SearchRequest{
				Offset: -20,
			},
			IsError: true,
			Response: ExpectedResponse{
				Err: "offset must be > 0",
			},
		},
	}
	server := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer server.Close()

	for caseNum, item := range cases {
		c := SearchClient{item.AccessToken, server.URL}
		res, err := c.FindUsers(item.Request)

		if err != nil && !item.IsError {
			t.Errorf("[%d] unexpected error: %#v", caseNum, err.Error())
		}
		if err == nil && item.IsError {
			t.Errorf("[%d] expected error, got nil", caseNum)
		}

		if err != nil && item.IsError && !reflect.DeepEqual(item.Response.Err, err.Error()) {
			t.Errorf("[%d] expected error %#v, got %#v", caseNum, item.Response.Err, err.Error())
		}

		if res != nil && len(item.Response.Users) != len(res.Users) {
			t.Errorf("[%d] wrong result, size of response is differ, expected %d, got %d", caseNum, len(res.Users), len(item.Response.Users))
		}

		if res != nil && !reflect.DeepEqual(item.Response.Users, res.Users) {
			t.Errorf("[%d] wrong result \n ", caseNum)
			for i := 0; i < len(item.Response.Users); i++ {
				var responseUser User = item.Response.Users[i]
				var expectedUser User = res.Users[i]

				if responseUser.ID != expectedUser.ID {
					fmt.Printf("expected: %d \n\ngot: %d\n", responseUser.ID, expectedUser.ID)
				}
				if responseUser.Age != expectedUser.Age {
					fmt.Printf("expected: %d \n\ngot: %d\n", responseUser.Age, expectedUser.Age)
				}
				if responseUser.Name != expectedUser.Name {
					fmt.Printf("expected: %s \n\ngot: %s\n", responseUser.Name, expectedUser.Name)
				}
				if s1, s2 := responseUser.About, expectedUser.About; s1 != s2 {
					fmt.Printf("expected: (%d): %q\n", len(responseUser.About), responseUser.About)
					fmt.Printf("got: (%d): %q\n", len(expectedUser.About), expectedUser.About)
				}
				if responseUser.Gender != expectedUser.Gender {
					fmt.Printf("expected: %s \n\ngot: %s\n", responseUser.Gender, expectedUser.Gender)
				}
			}
		}
	}
}

func TestFindUsersTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(2 * time.Second)
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	c := SearchClient{AccessToken, server.URL}

	testCase := TestCase{
		Request: SearchRequest{
			Limit:  15,
			Offset: 5,
		},
		IsError: true,
		Response: ExpectedResponse{
			Err: "timeout for",
		},
	}

	_, err := c.FindUsers(testCase.Request)
	if err == nil && testCase.IsError {
		t.Errorf("expected error, got nil")
	}
	if err != nil && testCase.IsError && !strings.Contains(err.Error(), testCase.Response.Err) {
		t.Errorf("expected timeout error, got %q", err.Error())
	}
}

func TestUnknownError(t *testing.T) {
	testCase := TestCase{
		Request: SearchRequest{
			Limit:  15,
			Offset: 5,
		},
		IsError: true,
		Response: ExpectedResponse{
			Err: "unknown error",
		},
	}

	c := SearchClient{}
	_, err := c.FindUsers(testCase.Request)
	if err == nil && testCase.IsError {
		t.Errorf("expected error, got nil")
	}
	if err != nil && testCase.IsError && !strings.Contains(err.Error(), testCase.Response.Err) {
		t.Errorf("expected timeout error, got %q", err.Error())
	}
}

func TestBadRequestNotGetError(t *testing.T) {
	cases := []TestCase{
		{
			Request: SearchRequest{
				Limit:  15,
				Offset: 5,
			},
			IsError: true,
		},
	}

	server := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer server.Close()

	for caseNum, item := range cases {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("AccessToken", AccessToken)

		rec := httptest.NewRecorder()
		SearchServer(rec, req)

		if item.IsError && rec.Code != http.StatusBadRequest {
			t.Errorf("[%d] expected status %d, got %d",
				caseNum, http.StatusBadRequest, rec.Code)
		}
	}
}

//TODO
/*
1. Тесты для отсортированного списка
2. Тесты для NextPage логики
3. Тесты для проверки статусов в client
4. Тесты для различной логики в server
*/
