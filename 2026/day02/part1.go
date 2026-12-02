package main

var colorModSix = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func partOne(input string) int {
	var currentPos int
	var currentDistance int
	var diff int

	for _, instruction := range input[:len(input)-1] {
		diff = ((colorModSix[instruction] - currentPos) + 6) % 6
		if diff == 0 {
			diff = 6
		}
		currentDistance += diff
		currentPos = colorModSix[instruction]
	}

	return currentDistance
}
