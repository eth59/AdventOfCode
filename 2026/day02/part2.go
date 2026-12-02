package main

func partTwo(input string) (res int) {
	var nbInstructions [6]int
	currentInstruction := colorModSix[rune(input[0])]
	lastInstruction := currentInstruction
	var diff int

	for _, instruction := range input[:len(input)-1] {
		nbInstructions[colorModSix[instruction]]++
	}

	res += 6 * nbInstructions[currentInstruction]

	for i := 1; i < 6; i++ {
		currentInstruction = (currentInstruction - 1 + 6) % 6

		if nbInstructions[currentInstruction] == 0 {
			continue
		}

		diff = ((currentInstruction - lastInstruction) + 6) % 6
		res += diff
		res += 6 * (nbInstructions[currentInstruction] - 1)

		lastInstruction = currentInstruction
	}

	return
}

// func partTwo(input string) (res int) {
// 	return 6 * (len(input) - 1) - 5
// }
