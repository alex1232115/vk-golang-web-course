package main

import (
	"cmp"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	AccessToken string = "password"
)

var (
	sortByFieldFunc func(a, b Client) int
	limit           int
	offset          int
	orderBy         int
	query           string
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
	Clients []Client `xml:"row"`
}

// SearchServer Тут писать SearchServer
func SearchServer(w http.ResponseWriter, r *http.Request) {

	if accessToken := r.Header.Get("AccessToken"); accessToken != AccessToken {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, err := io.WriteString(w, `{"error": "only GET method is available"}`)
		if err != nil {
			fmt.Println("Error while writing 400 response")
		}
		return
	}

	if !parseUrlParams(w, r) {
		return
	}
	// open file
	file, err := os.Open("dataset.xml")
	defer file.Close()

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Failed while opening file " + err.Error())
		return
	}
	// read file
	data, err := io.ReadAll(file)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Failed while reading file " + err.Error())
		return
	}

	// parsing xml to struct
	dataset := Dataset{}
	if err := xml.Unmarshal(data, &dataset); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Failed while parsing data from file " + err.Error())
		return
	}

	clients := dataset.Clients
	for i := range clients {
		clients[i].Name = clients[i].FirstName + " " + clients[i].LastName
	}

	// remove elems not contains query
	if query != "" {
		for i := 0; i < len(clients); {
			if !strings.Contains(clients[i].Name, query) && !strings.Contains(clients[i].About, query) {
				clients[i] = clients[len(clients)-1]
				clients = clients[:len(clients)-1]
			} else {
				i++
			}
		}
	}
	slices.SortFunc(clients, func(a, b Client) int {
		return sortByFieldFunc(a, b) * orderBy
	})

	if rIndex := offset + limit; rIndex < len(clients) {
		clients = clients[offset:rIndex]
	}
	// send by response
	bytes, err := json.Marshal(clients)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Printf("Can't marshal %#v to json", clients)
		return
	}
	w.Header().Set("Content-type", "application/json")
	_, err = w.Write(bytes)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Printf("Can't send response")
		return
	}
}

func parseUrlParams(w http.ResponseWriter, r *http.Request) bool {
	for key, _ := range r.URL.Query() {
		switch key {
		case "limit":
			limitVal, err := strconv.Atoi(r.URL.Query().Get(key))
			if err != nil {
				writeInvalidFieldMessage(w, key)
				return false
			}
			limit = limitVal
		case "offset":
			offsetVal, err := strconv.Atoi(r.URL.Query().Get(key))
			if err != nil {
				writeInvalidFieldMessage(w, key)
				return false
			}
			offset = offsetVal
		case "order_by":
			val, err := strconv.Atoi(r.URL.Query().Get(key))
			if err != nil || val != 0 && val != 1 && val != -1 {
				writeInvalidFieldMessage(w, key)
				return false
			}
			orderBy = val
		case "order_field":
			orderField := r.URL.Query().Get("order_field")
			if orderField == "Name" || orderField == "" {
				sortByFieldFunc = func(a, b Client) int { return strings.Compare(a.Name, b.Name) }
			} else if orderField == "Age" {
				sortByFieldFunc = func(a, b Client) int { return cmp.Compare(a.Age, b.Age) }
			} else if orderField == "Id" {
				sortByFieldFunc = func(a, b Client) int { return cmp.Compare(a.ID, b.ID) }
			} else {
				w.WriteHeader(http.StatusBadRequest)
				_, err := io.WriteString(w, fmt.Sprintf(`{"error": %#v"}`, ErrorBadOrderField))
				if err != nil {
					fmt.Println("Error while writing 400 response")
				}
				return false
			}
		case "query":
			query = r.URL.Query().Get("query")
		default:
			fmt.Println("Unknown url param", key)
		}
	}

	return true
}

func writeInvalidFieldMessage(w http.ResponseWriter, field string) {
	w.WriteHeader(http.StatusBadRequest)
	_, err := io.WriteString(w, fmt.Sprintf(`{"error": "invalid field: %#v"}`, field))
	if err != nil {
		fmt.Println("Error while writing 400 response: Message wasn't send")
	}
	fmt.Println("Can't parse some url param")
}
