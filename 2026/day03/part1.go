package main

import (
	"strings"
)

type Point struct {
	X int
	Y int
}

func partOne(input string) (res int) {
	trees := make(map[Point]bool)
	for y, line := range strings.Split(input, "\n") {
		for x, point := range line {
			if point == '#' {
				trees[Point{x, y}] = true
			}
		}
	}

	for point1 := range trees {
		for point2 := range trees {
			if point1.X == point2.X || point1.Y == point2.Y || abs(point1.X-point2.X) != abs(point1.Y-point2.Y) {
				continue
			}
			_, ok1 := trees[Point{point1.X, point2.Y}]
			_, ok2 := trees[Point{point2.X, point1.Y}]
			if ok1 && ok2 {
				res++
			}
		}
	}

	res /= 4

	return
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
