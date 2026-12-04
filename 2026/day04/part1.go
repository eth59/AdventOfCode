package main

import (
	"strings"
)

func partOne(input string) (res int) {
	for _, line := range strings.Split(input, "\n") {
		if len(line) == 0 {
			break
		}
		res += findShortestPattern(line)
	}
	return
}

func findShortestPattern(barcode string) int {
	for m := 1; m < len(barcode); m++ {
		isShortestPattern := true
		for i := 0; i < m; i++ {
			letter := '?'
			j := i
			for j < len(barcode) {
				if letter == '?' {
					letter = rune(barcode[j])
				} else if rune(barcode[j]) != '?' && rune(barcode[j]) != letter {
					isShortestPattern = false
					break
				}
				j += m
			}
			if !isShortestPattern {
				break
			}
		}
		if isShortestPattern {
			return m
		}
	}
	return len(barcode)
}
