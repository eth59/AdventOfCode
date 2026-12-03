package main

import (
	"strings"
)

type Point struct {
	X int
	Y int
}

func partTwo(input string) (res int) {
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
			if point1 == point2 {
				continue
			}
			deltaX := point2.X - point1.X
			deltaY := point2.Y - point1.Y
			_, ok1 := trees[Point{point2.X - deltaY, point2.Y + deltaX}]
			_, ok2 := trees[Point{point1.X - deltaY, point1.Y + deltaX}]
			if ok1 && ok2 {
				res++
			}
		}
	}

	res /= 4

	return
}
