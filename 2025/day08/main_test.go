package main

import "testing"

func BenchmarkPartOne(b *testing.B) {
	for b.Loop() {
		partOne(input, 1000)
	}
}

func BenchmarkPartTwo(b *testing.B) {
	for b.Loop() {
		partTwo(input)
	}
}
