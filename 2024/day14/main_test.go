package main

import "testing"

func BenchmarkPartOne(b *testing.B) {
	for b.Loop() {
		partOne(input, 101, 103)
	}
}

func BenchmarkPartTwo(b *testing.B) {
	for b.Loop() {
		partTwo(input, 101, 103)
	}
}
