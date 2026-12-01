package main

import (
	"strconv"
	"strings"
)

func partTwo(input string) (res int) {
	lines := strings.Split(input, "\n")
	var counts [1000]int
	countGroup := make(map[int][]int)

	for _, line := range lines {
		n, _ := strconv.Atoi(line)
		counts[n]++
	}

	for x, n := range counts {
		countGroup[n] = append(countGroup[n], x)
	}

	res = 1
	i := 0
	minCount := 1

	for i < 3 {
		for _, topCount := range countGroup[minCount] {
			res *= topCount
			i++
			if i >= 3 {
				break
			}
		}
		minCount++
	}

	return
}
