package main

import (
	"strconv"
	"strings"
)

func partOne(input string) (res int) {
	lines := strings.Split(input, "\n")
	var counts [1000]int
	countGroup := make(map[int][]int)
	maxCount := 0

	for _, line := range lines {
		n, _ := strconv.Atoi(line)
		counts[n]++
	}

	for x, n := range counts {
		if n > maxCount {
			maxCount = n
		}
		countGroup[n] = append(countGroup[n], x)
	}

	res = 1
	i := 0

	for i < 3 {
		for _, topCount := range countGroup[maxCount] {
			res *= topCount
			i++
			if i >= 3 {
				break
			}
		}
		maxCount--
	}

	return
}
