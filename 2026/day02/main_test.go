package main

import "testing"

func BenchmarkPartOne(b *testing.B) {
	for b.Loop() {
		partOne(input)
	}
}

func BenchmarkPartTwo(b *testing.B) {
	for b.Loop() {
		partTwo(input)
	}
}
