package main

import (
	"strings"
	"testing"
)

func BenchmarkStrConcatDummy(b *testing.B) {
	for b.Loop() {
		str := ""
		for j := 0; j < 1000; j++ {
			str += "123"
		}
	}
}

func BenchmarkStrConcatBuilder(b *testing.B) {
	for b.Loop() {
		var buff strings.Builder
		buff.Grow(3000)
		for j := 0; j < 1000; j++ {
			buff.WriteString("123")
		}
	}
}
