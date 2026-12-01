package main

import "testing"

func BenchmarkPartOne(b *testing.B) {
	for b.Loop() {
		partOne(input)
	}
}
