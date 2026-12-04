package main

import "strings"

func partTwo(input string) int {
	return findShortestPattern(strings.ReplaceAll(input, "\n", ""))
}
