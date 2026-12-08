package xml

import (
	"testing"
)

func BenchmarkCountStruct(b *testing.B) {
	for b.Loop() {
		CountStruct()
	}
}

func BenchmarkCountDecoder(b *testing.B) {
	for b.Loop() {
		CountDecoder()
	}
}
