package main

import (
	"bytes"
	"encoding/json"
	"sync"
	"testing"
)

type PublicPage struct {
	ID          int
	Name        string
	URL         string
	OwnerID     int
	ImageURL    string
	Tags        []string
	Description string
	Rules       string
}

var CoolGolangPublic = PublicPage{
	ID:          1,
	Name:        "CoolGolangPublic",
	URL:         "https://example.com",
	OwnerID:     100500,
	ImageURL:    "https://example.com/img.png",
	Tags:        []string{"programming", "go", "golang"},
	Description: "Best page about golang programming",
	Rules:       "",
}

var Pages = []PublicPage{
	CoolGolangPublic,
	CoolGolangPublic,
	CoolGolangPublic,
}

func BenchmarkAllocNew(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			data := bytes.NewBuffer(make([]byte, 0, 512))
			if err := json.NewEncoder(data).Encode(Pages); err != nil {
				b.Error(err)
				return
			}
		}
	})
}

var dataPool = sync.Pool{
	New: func() any {
		return bytes.NewBuffer(make([]byte, 0, 512))
	},
}

func BenchmarkAllocPool(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			data := dataPool.Get().(*bytes.Buffer)
			if err := json.NewEncoder(data).Encode(Pages); err != nil {
				b.Error(err)
				return
			}
			data.Reset()
			dataPool.Put(data)
		}
	})
}

/*
	go test -bench . -benchmem pool_test.go
*/
