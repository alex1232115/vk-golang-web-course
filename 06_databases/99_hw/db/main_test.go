package main

import (
	"database/sql"
	"fmt"
	"io"
	"reflect"
	"testing"

	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// CaseResponse
type CR map[string]interface{}

type Case struct {
	Method string // GET по-умолчанию в http.NewRequest если передали пустую строку
	Path   string
	Query  string
	Status int
	Result interface{}
	Body   interface{}
}

var (
	client = &http.Client{Timeout: time.Second}
)

func PrepareTestApis(db *sql.DB) {
	qs := []string{
		`DROP TABLE IF EXISTS items;`,

		`CREATE TABLE items (
  id int(11) NOT NULL AUTO_INCREMENT,
  title varchar(255) NOT NULL,
  description text NOT NULL,
  updated varchar(255) DEFAULT NULL,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;`,

		`INSERT INTO items (id, title, description, updated) VALUES
(1,	'database/sql',	'Рассказать про базы данных',	'rvasily'),
(2,	'memcache',	'Рассказать про мемкеш с примером использования',	NULL);`,

		`DROP TABLE IF EXISTS users;`,

		`CREATE TABLE users (
			user_id int(11) NOT NULL AUTO_INCREMENT,
  login varchar(255) NOT NULL,
  password varchar(255) NOT NULL,
  email varchar(255) NOT NULL,
  info text NOT NULL,
  updated varchar(255) DEFAULT NULL,
  PRIMARY KEY (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;`,

		`INSERT INTO users (user_id, login, password, email, info, updated) VALUES
(1,	'rvasily',	'love',	'rvasily@example.com',	'none',	NULL);`,
	}

	for _, q := range qs {
		_, err := db.Exec(q)
		if err != nil {
			panic(err)
		}
	}
}

func CleanupTestApis(db *sql.DB) {
	qs := []string{
		`DROP TABLE IF EXISTS items;`,
		`DROP TABLE IF EXISTS users;`,
	}
	for _, q := range qs {
		_, err := db.Exec(q)
		if err != nil {
			panic(err)
		}
	}
}

func TestApis(t *testing.T) {
	const (
		responseKey            = "response"
		errorKey               = "error"
		itemsPath              = "/items"
		recordsKey             = "records"
		databaseSQLTitle       = "database/sql"
		descriptionField       = "description"
		authorLogin            = "rvasily"
		recordKey              = "record"
		crudTitle              = "db_crud"
		createdItemPath        = "/items/3"
		crudDescription        = "Написать программу db_crud"
		firstUserPath          = "/users/1"
		userIDField            = "user_id"
		loginField             = "login"
		userPassword           = "love"
		emailField             = "email"
		infoField              = "info"
		updatedInfo            = "try update"
		updatedMarker          = "now"
		injectionLogin         = "qwerty'"
		injectionPassword      = "love\""
		titleField             = "title"
		databaseSQLDescription = "Рассказать про базы данных"
		updatedField           = "updated"
		passwordField          = "password"
		userEmail              = "rvasily@example.com"
	)
	db, err := sql.Open("mysql", DSN)
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	PrepareTestApis(db)

	// возможно вам будет удобно закомментировать это, чтобы смотреть результат после теста
	defer CleanupTestApis(db)

	handler, err := NewDBExplorer(db) //nolint:typecheck
	if err != nil {
		panic(err)
	}

	ts := httptest.NewServer(handler)

	cases := []Case{
		Case{
			Path: "/", // список таблиц
			Result: CR{
				responseKey: CR{
					"tables": []string{"items", "users"},
				},
			},
		},
		Case{
			Path:   "/unknown_table",
			Status: http.StatusNotFound,
			Result: CR{
				errorKey: "unknown table",
			},
		},
		Case{
			Path: itemsPath,
			Result: CR{
				responseKey: CR{
					recordsKey: []CR{
						CR{
							"id":             1,
							titleField:       databaseSQLTitle,
							descriptionField: databaseSQLDescription,
							updatedField:     authorLogin,
						},
						CR{
							"id":             2,
							titleField:       "memcache",
							descriptionField: "Рассказать про мемкеш с примером использования",
							updatedField:     nil,
						},
					},
				},
			},
		},
		Case{
			Path:  itemsPath,
			Query: "limit=1",
			Result: CR{
				responseKey: CR{
					recordsKey: []CR{
						CR{
							"id":             1,
							titleField:       databaseSQLTitle,
							descriptionField: databaseSQLDescription,
							updatedField:     authorLogin,
						},
					},
				},
			},
		},
		Case{
			Path:  itemsPath,
			Query: "limit=1&offset=1",
			Result: CR{
				responseKey: CR{
					recordsKey: []CR{
						CR{
							"id":             2,
							titleField:       "memcache",
							descriptionField: "Рассказать про мемкеш с примером использования",
							updatedField:     nil,
						},
					},
				},
			},
		},
		Case{
			Path: "/items/1",
			Result: CR{
				responseKey: CR{
					recordKey: CR{
						"id":             1,
						titleField:       databaseSQLTitle,
						descriptionField: databaseSQLDescription,
						updatedField:     authorLogin,
					},
				},
			},
		},
		Case{
			Path:   "/items/100500",
			Status: http.StatusNotFound,
			Result: CR{
				errorKey: "record not found",
			},
		},

		// тут идёт создание и редактирование
		Case{
			Path:   "/items/",
			Method: http.MethodPut,
			Body: CR{
				"id":             42, // auto increment primary key игнорируется при вставке
				titleField:       crudTitle,
				descriptionField: "",
			},
			Result: CR{
				responseKey: CR{
					"id": 3,
				},
			},
		},
		// это пример хрупкого теста
		// если много раз вызывать один и тот же тест - записи будут добавляться
		// поэтому придётся сделать сброс базы каждый раз в PrepareTestData
		Case{
			Path: createdItemPath,
			Result: CR{
				responseKey: CR{
					recordKey: CR{
						"id":             3,
						titleField:       crudTitle,
						descriptionField: "",
						updatedField:     nil,
					},
				},
			},
		},
		Case{
			Path:   createdItemPath,
			Method: http.MethodPost,
			Body: CR{
				descriptionField: crudDescription,
			},
			Result: CR{
				responseKey: CR{
					updatedField: 1,
				},
			},
		},
		Case{
			Path: createdItemPath,
			Result: CR{
				responseKey: CR{
					recordKey: CR{
						"id":             3,
						titleField:       crudTitle,
						descriptionField: crudDescription,
						updatedField:     nil,
					},
				},
			},
		},

		// обновление null-поля в таблице
		Case{
			Path:   createdItemPath,
			Method: http.MethodPost,
			Body: CR{
				updatedField: "autotests",
			},
			Result: CR{
				responseKey: CR{
					updatedField: 1,
				},
			},
		},
		Case{
			Path: createdItemPath,
			Result: CR{
				responseKey: CR{
					recordKey: CR{
						"id":             3,
						titleField:       crudTitle,
						descriptionField: crudDescription,
						updatedField:     "autotests",
					},
				},
			},
		},

		// обновление null-поля в таблице
		Case{
			Path:   createdItemPath,
			Method: http.MethodPost,
			Body: CR{
				updatedField: nil,
			},
			Result: CR{
				responseKey: CR{
					updatedField: 1,
				},
			},
		},
		Case{
			Path: createdItemPath,
			Result: CR{
				responseKey: CR{
					recordKey: CR{
						"id":             3,
						titleField:       crudTitle,
						descriptionField: crudDescription,
						updatedField:     nil,
					},
				},
			},
		},

		// ошибки
		Case{
			Path:   createdItemPath,
			Method: http.MethodPost,
			Status: http.StatusBadRequest,
			Body: CR{
				"id": 4, // primary key нельзя обновлять у существующей записи
			},
			Result: CR{
				errorKey: "field id have invalid type",
			},
		},
		Case{
			Path:   createdItemPath,
			Method: http.MethodPost,
			Status: http.StatusBadRequest,
			Body: CR{
				titleField: 42,
			},
			Result: CR{
				errorKey: "field title have invalid type",
			},
		},
		Case{
			Path:   createdItemPath,
			Method: http.MethodPost,
			Status: http.StatusBadRequest,
			Body: CR{
				titleField: nil,
			},
			Result: CR{
				errorKey: "field title have invalid type",
			},
		},

		Case{
			Path:   createdItemPath,
			Method: http.MethodPost,
			Status: http.StatusBadRequest,
			Body: CR{
				updatedField: 42,
			},
			Result: CR{
				errorKey: "field updated have invalid type",
			},
		},

		// удаление
		Case{
			Path:   createdItemPath,
			Method: http.MethodDelete,
			Result: CR{
				responseKey: CR{
					"deleted": 1,
				},
			},
		},
		Case{
			Path:   createdItemPath,
			Method: http.MethodDelete,
			Result: CR{
				responseKey: CR{
					"deleted": 0,
				},
			},
		},
		Case{
			Path:   createdItemPath,
			Status: http.StatusNotFound,
			Result: CR{
				errorKey: "record not found",
			},
		},

		// и немного по другой таблице
		Case{
			Path: firstUserPath,
			Result: CR{
				responseKey: CR{
					recordKey: CR{
						userIDField:   1,
						loginField:    authorLogin,
						passwordField: userPassword,
						emailField:    userEmail,
						infoField:     "none",
						updatedField:  nil,
					},
				},
			},
		},

		Case{
			Path:   firstUserPath,
			Method: http.MethodPost,
			Body: CR{
				infoField:    updatedInfo,
				updatedField: updatedMarker,
			},
			Result: CR{
				responseKey: CR{
					updatedField: 1,
				},
			},
		},
		Case{
			Path: firstUserPath,
			Result: CR{
				responseKey: CR{
					recordKey: CR{
						userIDField:   1,
						loginField:    authorLogin,
						passwordField: userPassword,
						emailField:    userEmail,
						infoField:     updatedInfo,
						updatedField:  updatedMarker,
					},
				},
			},
		},
		// ошибки
		Case{
			Path:   firstUserPath,
			Method: http.MethodPost,
			Status: http.StatusBadRequest,
			Body: CR{
				userIDField: 1, // primary key нельзя обновлять у существующей записи
			},
			Result: CR{
				errorKey: "field user_id have invalid type",
			},
		},
		// не забываем про sql-инъекции
		Case{
			Path:   "/users/",
			Method: http.MethodPut,
			Body: CR{
				userIDField:   2,
				loginField:    injectionLogin,
				passwordField: injectionPassword,
				"unkn_field":  userPassword,
			},
			Result: CR{
				responseKey: CR{
					userIDField: 2,
				},
			},
		},
		Case{
			Path: "/users/2",
			Result: CR{
				responseKey: CR{
					recordKey: CR{
						userIDField:   2,
						loginField:    injectionLogin,
						passwordField: injectionPassword,
						emailField:    "",
						infoField:     "",
						updatedField:  nil,
					},
				},
			},
		},
		// тут тоже возможна sql-инъекция
		// если пришло не число на вход - берём дефолтное значение для лимита-оффсета
		Case{
			Path:  "/users",
			Query: "limit=1'&offset=1\"",
			Result: CR{
				responseKey: CR{
					recordsKey: []CR{
						CR{
							userIDField:   1,
							loginField:    authorLogin,
							passwordField: userPassword,
							emailField:    userEmail,
							infoField:     updatedInfo,
							updatedField:  updatedMarker,
						},
						CR{
							userIDField:   2,
							loginField:    injectionLogin,
							passwordField: injectionPassword,
							emailField:    "",
							infoField:     "",
							updatedField:  nil,
						},
					},
				},
			},
		},
	}

	runCases(t, ts, db, cases)
}

func runCases(t *testing.T, ts *httptest.Server, db *sql.DB, cases []Case) {
	for idx, item := range cases {
		var (
			result   interface{}
			expected interface{}
			req      *http.Request
		)

		caseName := fmt.Sprintf("case %d: [%s] %s %s", idx, item.Method, item.Path, item.Query)

		// если у вас случилась это ошибка - значит вы не делаете где-то rows.Close и у вас текут соединения с базой
		// если такое случилось на первом тесте - значит вы не закрываете коннект где-то при инициализации в NewDBExplorer
		if db.Stats().OpenConnections != 1 {
			t.Fatalf("[%s] you have %d open connections, must be 1", caseName, db.Stats().OpenConnections)
		}

		if item.Method == "" || item.Method == http.MethodGet {
			var errNewReq error
			req, errNewReq = http.NewRequest(item.Method, ts.URL+item.Path+"?"+item.Query, nil)
			if errNewReq != nil {
				panic(errNewReq)
			}
		} else {
			data, errMarshal := json.Marshal(item.Body)
			if errMarshal != nil {
				panic(errMarshal)
			}
			reqBody := bytes.NewReader(data)
			var errNewReq error
			req, errNewReq = http.NewRequest(item.Method, ts.URL+item.Path, reqBody)
			if errNewReq != nil {
				panic(errNewReq)
			}
			req.Header.Add("Content-Type", "application/json")
		}

		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("[%s] request error: %v", caseName, err)
			continue
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("[%s] error readall: %v", caseName, err)
			continue
		}

		// fmt.Printf("[%s] body: %s\n", caseName, string(body))
		if item.Status == 0 {
			item.Status = http.StatusOK
		}

		if resp.StatusCode != item.Status {
			t.Fatalf("[%s] expected http status %v, got %v", caseName, item.Status, resp.StatusCode)
			continue
		}

		err = json.Unmarshal(body, &result)
		if err != nil {
			t.Fatalf("[%s] cant unpack json: %v", caseName, err)
			continue
		}

		// reflect.DeepEqual не работает если нам приходят разные типы
		// а там приходят разные типы (string VS interface{}) по сравнению с тем что в ожидаемом результате
		// этот маленький грязный хак конвертит данные сначала в json, а потом обратно в interface - получаем совместимые результаты
		// не используйте это в продакшен-коде - надо явно писать что ожидается интерфейс или использовать другой подход с точным форматом ответа
		data, err := json.Marshal(item.Result)
		if err != nil {
			t.Fatalf("[%s] cant marshal result json: %v", caseName, err)
			continue
		}
		err = json.Unmarshal(data, &expected)
		if err != nil {
			t.Fatalf("[%s] cant unmarshal expected json: %v", caseName, err)
			continue
		}

		if !reflect.DeepEqual(result, expected) {
			t.Fatalf("[%s] results not match\nGot : %#v\nWant: %#v", caseName, result, expected)
			continue
		}
	}

}
