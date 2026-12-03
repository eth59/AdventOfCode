package main

import (
	"strings"
)

type Point struct {
	X int
	Y int
}

func partTwo(input string) (res int) {
	lines := strings.Split(input, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	trees := make([]Point, 0, 1400)
	for y, line := range lines {
		for x, point := range line {
			if point == '#' {
				trees = append(trees, Point{x, y})
			}
		}
	}

	for _, point1 := range trees {
		for _, point2 := range trees {
			if point1.X == point2.X && point1.Y == point2.Y {
				continue
			}
			deltaX := point2.X - point1.X
			deltaY := point2.Y - point1.Y

			if point2.Y+deltaX >= len(lines) || point2.Y+deltaX < 0 ||
				point1.Y+deltaX >= len(lines) || point1.Y+deltaX < 0 ||
				point2.X-deltaY >= len(lines[0]) || point2.X-deltaY < 0 ||
				point1.X-deltaY >= len(lines[0]) || point1.X-deltaY < 0 {
				continue
			}

			if lines[point2.Y+deltaX][point2.X-deltaY] == '#' &&
				lines[point1.Y+deltaX][point1.X-deltaY] == '#' {
				res++
			}
		}
	}

	res /= 4

	return
}
