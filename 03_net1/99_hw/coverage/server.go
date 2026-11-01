package main

import (
	"cmp"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	AccessToken     = "password"
	orderFieldName  = "Name"
	orderFieldID    = "Id"
	orderFieldAge   = "Age"
	contentTypeJSON = "application/json"
)

type Client struct {
	ID        int    `xml:"id"`
	Age       int    `xml:"age"`
	FirstName string `xml:"first_name"`
	LastName  string `xml:"last_name"`
	About     string `xml:"about"`
	Name      string `xml:"-"`
	Gender    string `xml:"gender"`
}

type Dataset struct {
	XMLName xml.Name `xml:"root"`
	Clients []Client `xml:"row"`
}

// SearchServer searches the XML dataset and returns a JSON array of users.
func SearchServer(w http.ResponseWriter, r *http.Request) {
	serveSearch(w, r, "dataset.xml")
}

// The dataset path belongs to the handler, so tests need no mutable global configuration.
func serveSearch(w http.ResponseWriter, r *http.Request, datasetPath string) {
	if r.Header.Get("AccessToken") != AccessToken {
		writeJSON(w, http.StatusUnauthorized, SearchErrorResponse{Error: "bad AccessToken"})
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, SearchErrorResponse{Error: "only GET method is available"})
		return
	}

	req, err := parseSearchRequest(r.URL.Query())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, SearchErrorResponse{Error: err.Error()})
		return
	}
	clients, err := loadClients(datasetPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, SearchErrorResponse{Error: "cannot read dataset"})
		return
	}
	writeJSON(w, http.StatusOK, searchUsers(clients, req))
}

func parseSearchRequest(params url.Values) (SearchRequest, error) {
	req := SearchRequest{Query: params.Get("query"), OrderField: orderFieldName}
	integers := []struct {
		name         string
		destination  *int
		defaultValue int
		minimum      int
		maximum      int
	}{
		{"limit", &req.Limit, 25, 0, math.MaxInt},
		{"offset", &req.Offset, 0, 0, math.MaxInt},
		{"order_by", &req.OrderBy, OrderByAsIs, OrderByDesc, OrderByAsc},
	}
	for _, parameter := range integers {
		value := parameter.defaultValue
		if raw := params.Get(parameter.name); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil {
				return SearchRequest{}, fmt.Errorf("%s must be an integer", parameter.name)
			}
			value = parsed
		}
		if value < parameter.minimum || value > parameter.maximum {
			return SearchRequest{}, fmt.Errorf("%s is out of range", parameter.name)
		}
		*parameter.destination = value
	}

	// The assignment uses both "Age" and "age" in its examples.
	switch strings.ToLower(params.Get("order_field")) {
	case "", "name":
		req.OrderField = orderFieldName
	case "id":
		req.OrderField = orderFieldID
	case "age":
		req.OrderField = orderFieldAge
	default:
		return SearchRequest{}, errors.New(ErrorBadOrderField)
	}
	return req, nil
}

func loadClients(datasetPath string) ([]Client, error) {
	data, err := os.ReadFile(datasetPath)
	if err != nil {
		return nil, err
	}
	var dataset Dataset
	if err = xml.Unmarshal(data, &dataset); err != nil {
		return nil, err
	}
	for i := range dataset.Clients {
		dataset.Clients[i].Name = dataset.Clients[i].FirstName + " " + dataset.Clients[i].LastName
	}
	return dataset.Clients, nil
}

func searchUsers(clients []Client, req SearchRequest) []User {
	users := make([]User, 0, len(clients))
	for _, person := range clients {
		if strings.Contains(person.Name, req.Query) || strings.Contains(person.About, req.Query) {
			users = append(users, User{
				ID: person.ID, Name: person.Name, Age: person.Age,
				About: person.About, Gender: person.Gender,
			})
		}
	}
	if req.OrderBy != OrderByAsIs {
		slices.SortStableFunc(users, func(a, b User) int {
			var comparison int
			switch req.OrderField {
			case orderFieldID:
				comparison = cmp.Compare(a.ID, b.ID)
			case orderFieldAge:
				comparison = cmp.Compare(a.Age, b.Age)
			default:
				comparison = strings.Compare(a.Name, b.Name)
			}
			return comparison * req.OrderBy
		})
	}
	if req.Offset >= len(users) {
		return []User{}
	}
	// Slice off the offset first to avoid overflow in offset + limit.
	users = users[req.Offset:]
	return users[:min(req.Limit, len(users))]
}

func writeJSON(w http.ResponseWriter, status int, response any) {
	data, err := json.Marshal(response)
	if err != nil {
		log.Printf("cannot encode response: %v", err)
		status = http.StatusInternalServerError
		data = []byte(`{"Error":"cannot encode response"}`)
	}
	w.Header().Set("Content-Type", contentTypeJSON)
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		// The status has already been sent; only logging is possible here.
		log.Printf("cannot write response: %v", err)
	}
}
