package main

import (
	"strings"
)

func partOne(input string) (res int) {
	lines := strings.Split(input, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for y1, line := range lines {
		for x1, point := range line {
			if point != '#' {
				continue
			}

			for i := range line[x1+1:] {
				x2 := x1 + i + 1
				if rune(lines[y1][x2]) != '#' {
					continue
				}
				y2 := y1 + x2 - x1
				if y2 >= len(lines) || x2 >= len(line) {
					break
				}
				if rune(lines[y2][x1]) == '#' && rune(lines[y2][x2]) == '#' {
					res++
				}
			}
		}
	}
	return
}
