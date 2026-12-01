package main

import "testing"

func BenchmarkPartOne(b *testing.B) {
	for b.Loop() {
		partOne(input, 1024, 71, 71)
	}
}

func BenchmarkPartTwo(b *testing.B) {
	for b.Loop() {
		partTwo(input, 71, 71)
	}
}
