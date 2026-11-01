package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

const (
	testBoydName     = "Boyd Wolf"
	testAdaName      = "Ada Lovelace"
	testFemale       = "female"
	testUnauthorized = "bad AccessToken"
	testServerError  = "SearchServer fatal error"
)

type TestCase struct {
	Name        string
	Request     SearchRequest
	AccessToken string
	IsError     bool
	Response    ExpectedResponse
}

type ExpectedResponse struct {
	Users    []User
	NextPage bool
	Err      string
}

func newTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func datasetFile(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dataset.xml")
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func configuredServer(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serveSearch(w, r, path)
	}
}

func assertSearchResponse(t *testing.T, got *SearchResponse, err error, want SearchResponse) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected a non-nil response")
	}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("got %+v; want %+v", *got, want)
	}
}

func assertClientError(t *testing.T, got *SearchResponse, err error, prefix string) {
	t.Helper()
	if got != nil || err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Fatalf("got %+v, %v; want nil and error starting with %q", got, err, prefix)
	}
}

func TestRequestSuccess(t *testing.T) {
	boyd := User{
		ID: 0, Name: testBoydName, Age: 22, Gender: "male",
		About: "Nulla cillum enim voluptate consequat laborum esse excepteur occaecat commodo nostrud excepteur ut cupidatat. Occaecat minim incididunt ut proident ad sint nostrud ad laborum sint pariatur. Ut nulla commodo dolore officia. Consequat anim eiusmod amet commodo eiusmod deserunt culpa. Ea sit dolore nostrud cillum proident nisi mollit est Lorem pariatur. Lorem aute officia deserunt dolor nisi aliqua consequat nulla nostrud ipsum irure id deserunt dolore. Minim reprehenderit nulla exercitation labore ipsum.\n",
	}
	cases := []TestCase{
		{Name: "invalid token", AccessToken: "invalid", IsError: true, Response: ExpectedResponse{Err: testUnauthorized}},
		{Name: "missing token", IsError: true, Response: ExpectedResponse{Err: testUnauthorized}},
		{Name: "name in real XML", Request: SearchRequest{Limit: 30, Query: testBoydName, OrderField: orderFieldID, OrderBy: OrderByAsc}, AccessToken: AccessToken, Response: ExpectedResponse{Users: []User{boyd}}},
		{Name: "about in real XML", Request: SearchRequest{Limit: 5, Query: "Minim reprehenderit nulla exercitation labore ipsum."}, AccessToken: AccessToken, Response: ExpectedResponse{Users: []User{boyd}}},
		{Name: "offset beyond matches", Request: SearchRequest{Limit: 30, Offset: 36, Query: testBoydName}, AccessToken: AccessToken, Response: ExpectedResponse{Users: []User{}}},
		{Name: "negative limit", Request: SearchRequest{Limit: -25}, IsError: true, Response: ExpectedResponse{Err: "limit must be > 0"}},
		{Name: "negative offset", Request: SearchRequest{Offset: -20}, IsError: true, Response: ExpectedResponse{Err: "offset must be > 0"}},
	}
	server := newTestServer(t, SearchServer)
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			c := SearchClient{AccessToken: tc.AccessToken, URL: server.URL}
			got, err := c.FindUsers(tc.Request)
			if tc.IsError {
				assertClientError(t, got, err, tc.Response.Err)
				if err.Error() != tc.Response.Err {
					t.Fatalf("error=%q; want %q", err.Error(), tc.Response.Err)
				}
				return
			}
			assertSearchResponse(t, got, err, SearchResponse{Users: tc.Response.Users, NextPage: tc.Response.NextPage})
		})
	}
}

const testDataset = `<root>
<row><id>3</id><first_name>Zoe</first_name><last_name>Fox</last_name><age>30</age><about>Go &amp; networks</about><gender>female</gender></row>
<row><id>1</id><first_name>Ada</first_name><last_name>Lovelace</last_name><age>40</age><about>Mathematics</about><gender>female</gender></row>
<row><id>4</id><first_name>Bob</first_name><last_name>Stone</last_name><age>20</age><about>Go developer</about><gender>male</gender></row>
<row><id>2</id><first_name>Ada</first_name><last_name>Lovelace</last_name><age>30</age><about>Networks</about><gender>female</gender></row>
</root>`

func TestFindUsersSearchAndPagination(t *testing.T) {
	server := newTestServer(t, configuredServer(datasetFile(t, testDataset)))
	c := SearchClient{AccessToken: AccessToken, URL: server.URL}
	zoe := User{ID: 3, Name: "Zoe Fox", Age: 30, About: "Go & networks", Gender: testFemale}
	ada := User{ID: 1, Name: testAdaName, Age: 40, About: "Mathematics", Gender: testFemale}
	bob := User{ID: 4, Name: "Bob Stone", Age: 20, About: "Go developer", Gender: "male"}
	otherAda := User{ID: 2, Name: testAdaName, Age: 30, About: "Networks", Gender: testFemale}
	cases := []struct {
		name string
		req  SearchRequest
		want SearchResponse
	}{
		{"file order", SearchRequest{Limit: 10}, SearchResponse{Users: []User{zoe, ada, bob, otherAda}}},
		{"default name ascending", SearchRequest{Limit: 10, OrderBy: OrderByAsc}, SearchResponse{Users: []User{ada, otherAda, bob, zoe}}},
		{"name descending stable ties", SearchRequest{Limit: 10, OrderField: orderFieldName, OrderBy: OrderByDesc}, SearchResponse{Users: []User{zoe, bob, ada, otherAda}}},
		{"id ascending", SearchRequest{Limit: 10, OrderField: orderFieldID, OrderBy: OrderByAsc}, SearchResponse{Users: []User{ada, otherAda, zoe, bob}}},
		{"id descending", SearchRequest{Limit: 10, OrderField: orderFieldID, OrderBy: OrderByDesc}, SearchResponse{Users: []User{bob, zoe, otherAda, ada}}},
		{"age ascending stable ties", SearchRequest{Limit: 10, OrderField: orderFieldAge, OrderBy: OrderByAsc}, SearchResponse{Users: []User{bob, zoe, otherAda, ada}}},
		{"lowercase age descending", SearchRequest{Limit: 10, OrderField: "age", OrderBy: OrderByDesc}, SearchResponse{Users: []User{ada, zoe, otherAda, bob}}},
		{"first name", SearchRequest{Limit: 10, Query: "Ada"}, SearchResponse{Users: []User{ada, otherAda}}},
		{"last name", SearchRequest{Limit: 10, Query: "Fox"}, SearchResponse{Users: []User{zoe}}},
		{"full name", SearchRequest{Limit: 10, Query: testAdaName}, SearchResponse{Users: []User{ada, otherAda}}},
		{"about preserves file order", SearchRequest{Limit: 10, Query: "Go"}, SearchResponse{Users: []User{zoe, bob}}},
		{"escaped query", SearchRequest{Limit: 10, Query: "Go & networks"}, SearchResponse{Users: []User{zoe}}},
		{"case sensitive", SearchRequest{Limit: 10, Query: "ada"}, SearchResponse{Users: []User{}}},
		{"no matches", SearchRequest{Limit: 10, Query: "missing"}, SearchResponse{Users: []User{}}},
		{"first page", SearchRequest{Limit: 2, OrderField: orderFieldID, OrderBy: OrderByAsc}, SearchResponse{Users: []User{ada, otherAda}, NextPage: true}},
		{"last full page", SearchRequest{Limit: 2, Offset: 2, OrderField: orderFieldID, OrderBy: OrderByAsc}, SearchResponse{Users: []User{zoe, bob}}},
		{"last partial page", SearchRequest{Limit: 2, Offset: 3, OrderField: orderFieldID, OrderBy: OrderByAsc}, SearchResponse{Users: []User{bob}}},
		{"offset equals size", SearchRequest{Limit: 2, Offset: 4}, SearchResponse{Users: []User{}}},
		{"large offset", SearchRequest{Limit: 2, Offset: math.MaxInt}, SearchResponse{Users: []User{}}},
		{"zero limit", SearchRequest{}, SearchResponse{Users: []User{}, NextPage: true}},
		{"filter sort paginate", SearchRequest{Limit: 1, Offset: 1, Query: "Go", OrderField: orderFieldID, OrderBy: OrderByDesc}, SearchResponse{Users: []User{zoe}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := c.FindUsers(tc.req)
			assertSearchResponse(t, got, err, tc.want)
		})
	}
}

func TestFindUsersRealDatasetPages(t *testing.T) {
	server := newTestServer(t, SearchServer)
	c := SearchClient{AccessToken: AccessToken, URL: server.URL}
	for _, limit := range []int{25, 100, math.MaxInt} {
		t.Run(fmt.Sprintf("limit %d", limit), func(t *testing.T) {
			got, err := c.FindUsers(SearchRequest{Limit: limit, OrderField: orderFieldID, OrderBy: OrderByAsc})
			if err != nil || got == nil {
				t.Fatalf("got %+v, %v", got, err)
			}
			if len(got.Users) != 25 || !got.NextPage {
				t.Fatalf("got %d users, NextPage=%v; want 25 and true", len(got.Users), got.NextPage)
			}
			for i, user := range got.Users {
				if user.ID != i {
					t.Errorf("user[%d].ID=%d; want %d", i, user.ID, i)
				}
			}
		})
	}
}

func TestFindUsersTimeout(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		// Cancellation releases the handler as soon as the client times out.
		<-r.Context().Done()
	})
	c := SearchClient{AccessToken: AccessToken, URL: server.URL}
	got, err := c.FindUsers(SearchRequest{Limit: 15, Offset: 5})
	assertClientError(t, got, err, "timeout for ")
	if want := "timeout for limit=16&offset=5&order_by=0&order_field=&query="; err.Error() != want {
		t.Fatalf("error=%q; want %q", err.Error(), want)
	}
}

func TestUnknownError(t *testing.T) {
	c := SearchClient{URL: "ftp://example.test"}
	got, err := c.FindUsers(SearchRequest{Limit: 15, Offset: 5})
	assertClientError(t, got, err, "unknown error ")
}

func TestFindUsersRequest(t *testing.T) {
	const token = "test-token"
	const query = "Go & C++ / Привет?"
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		want := url.Values{
			"limit": {"8"}, "offset": {"3"}, "query": {query},
			"order_field": {orderFieldAge}, "order_by": {"-1"},
		}
		if r.Method != http.MethodGet || r.Header.Get("AccessToken") != token || !reflect.DeepEqual(r.URL.Query(), want) {
			t.Errorf("unexpected request: method=%s token=%q params=%v", r.Method, r.Header.Get("AccessToken"), r.URL.Query())
		}
		writeTestResponse(t, w, http.StatusOK, "[]")
	})
	c := SearchClient{AccessToken: token, URL: server.URL}
	got, err := c.FindUsers(SearchRequest{Limit: 7, Offset: 3, Query: query, OrderField: orderFieldAge, OrderBy: OrderByDesc})
	assertSearchResponse(t, got, err, SearchResponse{Users: []User{}})
}

func writeTestResponse(t *testing.T, w http.ResponseWriter, status int, body string) {
	t.Helper()
	w.WriteHeader(status)
	if _, err := w.Write([]byte(body)); err != nil {
		t.Errorf("write response: %v", err)
	}
}

func TestFindUsersHTTPFailures(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"unauthorized", http.StatusUnauthorized, "", testUnauthorized},
		{"server error", http.StatusInternalServerError, "", testServerError},
		{"invalid error JSON", http.StatusBadRequest, "{", "cant unpack error json:"},
		{"invalid order field", http.StatusBadRequest, `{"Error":"OrderField invalid"}`, "OrderFeld unknown invalid"},
		{"other bad request", http.StatusBadRequest, `{"Error":"invalid limit"}`, "unknown bad request error: invalid limit"},
		{"invalid result JSON", http.StatusOK, "{", "cant unpack result json:"},
		{"wrong result type", http.StatusOK, `{}`, "cant unpack result json:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				writeTestResponse(t, w, tc.status, tc.body)
			})
			c := SearchClient{AccessToken: AccessToken, URL: server.URL}
			got, err := c.FindUsers(SearchRequest{Limit: 1, OrderField: "unknown"})
			assertClientError(t, got, err, tc.want)
		})
	}
}

func TestBadRequestNotGetError(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/", nil)
			req.Header.Set("AccessToken", AccessToken)
			rec := httptest.NewRecorder()
			SearchServer(rec, req)
			assertServerError(t, rec, http.StatusMethodNotAllowed, "only GET method is available")
			if rec.Header().Get("Allow") != http.MethodGet {
				t.Errorf("Allow=%q; want GET", rec.Header().Get("Allow"))
			}
		})
	}
}

func assertServerError(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	if rec.Code != status || rec.Header().Get("Content-Type") != contentTypeJSON {
		t.Fatalf("status=%d headers=%v; want %d and JSON", rec.Code, rec.Header(), status)
	}
	var response SearchErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != message {
		t.Errorf("error=%q; want %q", response.Error, message)
	}
}

func recordSearch(target, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Header.Set("AccessToken", AccessToken)
	rec := httptest.NewRecorder()
	serveSearch(rec, req, path)
	return rec
}

func TestSearchServerInvalidParameters(t *testing.T) {
	cases := []struct{ query, want string }{
		{"limit=abc", "limit must be an integer"},
		{"limit=-1", "limit is out of range"},
		{"limit=999999999999999999999999", "limit must be an integer"},
		{"offset=abc", "offset must be an integer"},
		{"offset=-1", "offset is out of range"},
		{"offset=999999999999999999999999", "offset must be an integer"},
		{"order_by=abc", "order_by must be an integer"},
		{"order_by=-2", "order_by is out of range"},
		{"order_by=2", "order_by is out of range"},
		{"order_field=About", ErrorBadOrderField},
		{"order_field=unknown&order_by=0", ErrorBadOrderField},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			t.Parallel()
			rec := recordSearch("/?"+tc.query, "dataset.xml")
			assertServerError(t, rec, http.StatusBadRequest, tc.want)
		})
	}
	server := newTestServer(t, SearchServer)
	c := SearchClient{AccessToken: AccessToken, URL: server.URL}
	got, err := c.FindUsers(SearchRequest{Limit: 1, OrderField: "About"})
	assertClientError(t, got, err, "OrderFeld About invalid")
	got, err = c.FindUsers(SearchRequest{Limit: 1, OrderBy: 2})
	assertClientError(t, got, err, "unknown bad request error: order_by is out of range")
}

func TestSearchServerDatasetFailures(t *testing.T) {
	cases := []struct{ name, path string }{
		{"missing file", filepath.Join(t.TempDir(), "missing.xml")},
		{"directory", t.TempDir()},
		{"malformed XML", datasetFile(t, "<root><row>")},
		{"invalid age", datasetFile(t, "<root><row><age>abc</age></row></root>")},
		{"wrong root", datasetFile(t, "<users></users>")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := recordSearch("/", tc.path)
			assertServerError(t, rec, http.StatusInternalServerError, "cannot read dataset")
			server := newTestServer(t, configuredServer(tc.path))
			c := SearchClient{AccessToken: AccessToken, URL: server.URL}
			got, err := c.FindUsers(SearchRequest{Limit: 1})
			assertClientError(t, got, err, testServerError)
		})
	}
}

func TestSearchServerDirectPagination(t *testing.T) {
	path := datasetFile(t, testDataset)
	cases := []struct {
		query string
		ids   []int
	}{
		{"", []int{3, 1, 4, 2}},
		{"limit=0", []int{}},
		{"limit=1&offset=1&order_field=Id&order_by=1", []int{2}},
		{"limit=2&offset=3&order_field=Id&order_by=1", []int{4}},
		{"limit=2&offset=4", []int{}},
		{"limit=2&offset=5", []int{}},
		{"limit=5&order_by=1", []int{1, 2, 4, 3}},
		{"limit=5&order_by=0", []int{3, 1, 4, 2}},
		{"limit=" + strconv.Itoa(math.MaxInt) + "&offset=1", []int{1, 4, 2}},
		{"limit=2&offset=" + strconv.Itoa(math.MaxInt), []int{}},
		{"limit=5&query=Go", []int{3, 4}},
		{"limit=5", []int{3, 1, 4, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			rec := recordSearch("/?"+tc.query, path)
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != contentTypeJSON {
				t.Fatalf("status=%d headers=%v", rec.Code, rec.Header())
			}
			var users []User
			if err := json.Unmarshal(rec.Body.Bytes(), &users); err != nil {
				t.Fatal(err)
			}
			ids := make([]int, 0, len(users))
			for _, user := range users {
				ids = append(ids, user.ID)
			}
			if users == nil || !reflect.DeepEqual(ids, tc.ids) {
				t.Fatalf("got %s; want IDs %v as a JSON array", rec.Body.String(), tc.ids)
			}
		})
	}
}

func TestSearchServerEmptyDataset(t *testing.T) {
	server := newTestServer(t, configuredServer(datasetFile(t, "<root></root>")))
	c := SearchClient{AccessToken: AccessToken, URL: server.URL}
	got, err := c.FindUsers(SearchRequest{Limit: 5})
	assertSearchResponse(t, got, err, SearchResponse{Users: []User{}})
}

type failingResponseWriter struct {
	header   http.Header
	statuses []int
}

func (w *failingResponseWriter) Header() http.Header       { return w.header }
func (w *failingResponseWriter) WriteHeader(status int)    { w.statuses = append(w.statuses, status) }
func (w *failingResponseWriter) Write([]byte) (int, error) { return 0, errTest }

func TestWriteJSONFailures(t *testing.T) {
	t.Run("marshal failure", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeJSON(rec, http.StatusOK, make(chan int))
		assertServerError(t, rec, http.StatusInternalServerError, "cannot encode response")
	})
	t.Run("write failure keeps status", func(t *testing.T) {
		w := &failingResponseWriter{header: make(http.Header)}
		writeJSON(w, http.StatusOK, []User{})
		if !reflect.DeepEqual(w.statuses, []int{http.StatusOK}) || w.Header().Get("Content-Type") != contentTypeJSON {
			t.Fatalf("unexpected response metadata: %+v", w)
		}
	})
}
