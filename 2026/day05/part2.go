package main

func partTwo(input string) int {
	buttons := parseButtons(input)
	var seen [10000]bool
	var screen int

	return solvePartTwo(buttons, screen, &seen)
}

func solvePartTwo(buttons []Button, screen int, seen *[10000]bool) (res int) {
	for _, button := range buttons {
		screenPostButton := button.op(screen, button.n1, button.n2)
		if screenPostButton > 9999 {
			continue
		}
		if !seen[screenPostButton] {
			seen[screenPostButton] = true
			res += screenPostButton
			res += solvePartTwo(buttons, screenPostButton, seen)
		}
	}
	return
}
