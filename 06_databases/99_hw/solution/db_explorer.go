package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
)

const (
	explorerKindInt    = "int"
	explorerKindFloat  = "float"
	explorerKindString = "string"
)

type explorerColumn struct {
	name     string
	kind     string
	nullable bool
	primary  bool
}

type explorerTable struct {
	name    string
	columns []explorerColumn
	primary string
}

type dbExplorer struct {
	db     *sql.DB
	tables map[string]explorerTable
	names  []string
}

// NewDBExplorer читает схему один раз. После этого обработчики только читают её,
// поэтому параллельным HTTP-запросам не нужна блокировка метаданных.
func NewDBExplorer(db *sql.DB) (http.Handler, error) {
	explorer := &dbExplorer{db: db, tables: make(map[string]explorerTable), names: make([]string, 0)}
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		explorer.names = append(explorer.names, name)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	// Закрываем SHOW TABLES до следующих запросов, в том числе при MaxOpenConns=1.
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for _, name := range explorer.names {
		table, err := explorer.loadTable(name)
		if err != nil {
			return nil, err
		}
		explorer.tables[name] = table
	}
	// Замыкание удерживает структуру со всеми зависимостями вместо глобальных переменных.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		explorer.serveHTTP(w, r)
	}), nil
}

func quoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

func columnKind(mysqlType string) string {
	base := strings.ToLower(strings.Fields(mysqlType)[0])
	if index := strings.IndexByte(base, '('); index >= 0 {
		base = base[:index]
	}
	switch base {
	case "tinyint", "smallint", "mediumint", explorerKindInt, "integer", "bigint", "year":
		return explorerKindInt
	case explorerKindFloat, "double", "decimal", "numeric", "real":
		return explorerKindFloat
	default:
		return explorerKindString
	}
}

func (e *dbExplorer) loadTable(name string) (explorerTable, error) {
	table := explorerTable{name: name}
	rows, err := e.db.Query("SHOW FULL COLUMNS FROM " + quoteIdentifier(name))
	if err != nil {
		return table, err
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return table, err
	}
	for rows.Next() {
		values := make([]interface{}, len(names))
		pointers := make([]interface{}, len(names))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return table, err
		}
		metadata := make(map[string]string, len(names))
		for i, key := range names {
			if bytes, ok := values[i].([]byte); ok {
				metadata[key] = string(bytes)
			} else if values[i] != nil {
				metadata[key] = fmt.Sprint(values[i])
			}
		}
		column := explorerColumn{
			name: metadata["Field"], kind: columnKind(metadata["Type"]),
			nullable: metadata["Null"] == "YES", primary: metadata["Key"] == "PRI",
		}
		if column.primary {
			if table.primary != "" {
				return table, fmt.Errorf("table %s has a composite primary key", name)
			}
			table.primary = column.name
		}
		table.columns = append(table.columns, column)
	}
	return table, rows.Err()
}

func writeExplorerJSON(w http.ResponseWriter, status int, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		status = http.StatusInternalServerError
		data = []byte(`{"error":"internal server error"}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err = w.Write(data); err != nil {
		log.Printf("write response: %v", err)
	}
}

func explorerError(w http.ResponseWriter, status int, message string) {
	writeExplorerJSON(w, status, map[string]interface{}{"error": message})
}

func explorerResponse(w http.ResponseWriter, value interface{}) {
	writeExplorerJSON(w, http.StatusOK, map[string]interface{}{"response": value})
}

func (e *dbExplorer) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		if r.Method != http.MethodGet {
			explorerError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		explorerResponse(w, map[string]interface{}{"tables": e.names})
		return
	}
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), "/"), "/")
	table, ok := e.tables[parts[0]]
	if !ok {
		explorerError(w, http.StatusNotFound, "unknown table")
		return
	}
	if len(parts) > 2 || (len(parts) == 2 && parts[1] == "") {
		explorerError(w, http.StatusNotFound, "record not found")
		return
	}
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			e.selectRecords(w, r, table, nil)
		case http.MethodPut:
			e.writeRecord(w, r, table, nil)
		default:
			explorerError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}
	// ID проверяем до SQL: MySQL иначе может привести строку "1 OR 1=1" к числу 1.
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		explorerError(w, http.StatusNotFound, "record not found")
		return
	}
	if table.primary == "" {
		explorerError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	switch r.Method {
	case http.MethodGet:
		e.selectRecords(w, r, table, &id)
	case http.MethodPost:
		e.writeRecord(w, r, table, &id)
	case http.MethodDelete:
		query := "DELETE FROM " + quoteIdentifier(table.name) + " WHERE " + quoteIdentifier(table.primary) + " = ?"
		result, err := e.db.ExecContext(r.Context(), query, id)
		e.writeAffected(w, result, err, "deleted")
	default:
		explorerError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func paginationValue(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return fallback
	}
	return value
}

func (e *dbExplorer) selectRecords(w http.ResponseWriter, r *http.Request, table explorerTable, id *int64) {
	query := "SELECT * FROM " + quoteIdentifier(table.name)
	var args []interface{}
	if id != nil {
		query += " WHERE " + quoteIdentifier(table.primary) + " = ?"
		args = append(args, *id)
	} else {
		query += " LIMIT ? OFFSET ?"
		args = append(args, paginationValue(r.URL.Query().Get("limit"), 5), paginationValue(r.URL.Query().Get("offset"), 0))
	}
	rows, err := e.db.QueryContext(r.Context(), query, args...)
	if err != nil {
		explorerError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		explorerError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	kinds := make(map[string]string, len(table.columns))
	for _, column := range table.columns {
		kinds[column.name] = column.kind
	}
	records := make([]map[string]interface{}, 0)
	for rows.Next() {
		values := make([]interface{}, len(columns))
		pointers := make([]interface{}, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			explorerError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		record := make(map[string]interface{}, len(columns))
		for i, name := range columns {
			value, err := normalizeDBValue(values[i], kinds[name])
			if err != nil {
				explorerError(w, http.StatusInternalServerError, "internal server error")
				return
			}
			record[name] = value
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		explorerError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if id != nil {
		if len(records) == 0 {
			explorerError(w, http.StatusNotFound, "record not found")
			return
		}
		explorerResponse(w, map[string]interface{}{"record": records[0]})
		return
	}
	explorerResponse(w, map[string]interface{}{"records": records})
}

func normalizeDBValue(value interface{}, kind string) (interface{}, error) {
	if value == nil {
		return nil, nil
	}
	// Драйвер MySQL часто возвращает текст и DECIMAL как []byte.
	// Без преобразования json.Marshal кодирует []byte в base64.
	if bytes, ok := value.([]byte); ok {
		value = string(bytes)
	}
	if text, ok := value.(string); ok {
		switch kind {
		case explorerKindInt:
			if strings.HasPrefix(text, "-") {
				return strconv.ParseInt(text, 10, 64)
			}
			return strconv.ParseUint(text, 10, 64)
		case explorerKindFloat:
			return strconv.ParseFloat(text, 64)
		}
	}
	return value, nil
}

func readExplorerBody(r *http.Request) (map[string]interface{}, error) {
	decoder := json.NewDecoder(r.Body)
	decoder.UseNumber() // Сохраняем целые числа без потери точности float64.
	var body map[string]interface{}
	if err := decoder.Decode(&body); err != nil {
		return nil, err
	}
	if body == nil {
		return nil, fmt.Errorf("expected JSON object")
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("expected a single JSON object")
	}
	return body, nil
}

func validateExplorerValue(column explorerColumn, value interface{}) (interface{}, bool) {
	if value == nil {
		return nil, column.nullable
	}
	switch column.kind {
	case explorerKindString:
		text, ok := value.(string)
		return text, ok
	case explorerKindInt:
		number, ok := value.(json.Number)
		if !ok {
			return nil, false
		}
		integer, err := number.Int64()
		return integer, err == nil
	case explorerKindFloat:
		number, ok := value.(json.Number)
		if !ok {
			return nil, false
		}
		floating, err := number.Float64()
		return floating, err == nil && !math.IsInf(floating, 0) && !math.IsNaN(floating)
	}
	return nil, false
}

func (e *dbExplorer) writeRecord(w http.ResponseWriter, r *http.Request, table explorerTable, id *int64) {
	body, err := readExplorerBody(r)
	if err != nil {
		explorerError(w, http.StatusBadRequest, "invalid json")
		return
	}
	fields := make([]string, 0, len(table.columns))
	placeholders := make([]string, 0, len(table.columns))
	args := make([]interface{}, 0, len(table.columns)+1)
	// Итерируемся по схеме, поэтому неизвестные поля не попадают в SQL.
	for _, column := range table.columns {
		value, exists := body[column.name]
		if column.primary {
			if id != nil && exists {
				explorerError(w, http.StatusBadRequest, "field "+column.name+" have invalid type")
				return
			}
			continue
		}
		if !exists {
			if id != nil {
				continue // При обновлении пропущенные поля остаются прежними.
			}
			if !column.nullable {
				switch column.kind {
				case explorerKindString:
					value = ""
				default:
					value = json.Number("0")
				}
			}
		}
		value, valid := validateExplorerValue(column, value)
		if !valid {
			explorerError(w, http.StatusBadRequest, "field "+column.name+" have invalid type")
			return
		}
		field := quoteIdentifier(column.name)
		if id != nil {
			field += " = ?"
		}
		fields = append(fields, field)
		placeholders = append(placeholders, "?")
		args = append(args, value)
	}
	if id != nil {
		if len(fields) == 0 {
			explorerResponse(w, map[string]interface{}{"updated": 0})
			return
		}
		query := "UPDATE " + quoteIdentifier(table.name) + " SET " + strings.Join(fields, ", ") + " WHERE " + quoteIdentifier(table.primary) + " = ?"
		args = append(args, *id)
		result, execErr := e.db.ExecContext(r.Context(), query, args...)
		e.writeAffected(w, result, execErr, "updated")
		return
	}
	query := "INSERT INTO " + quoteIdentifier(table.name) + " (" + strings.Join(fields, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ")"
	result, err := e.db.ExecContext(r.Context(), query, args...)
	if err != nil {
		explorerError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	insertedID, err := result.LastInsertId()
	if err != nil {
		explorerError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	explorerResponse(w, map[string]interface{}{table.primary: insertedID})
}

func (e *dbExplorer) writeAffected(w http.ResponseWriter, result sql.Result, err error, key string) {
	if err != nil {
		explorerError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		explorerError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	explorerResponse(w, map[string]interface{}{key: count})
}
