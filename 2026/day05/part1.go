package main

import (
	"strconv"
	"strings"
)

type Button struct {
	op func(int, int, int) int
	n1 int
	n2 int
}

func partOne(input string) (res int) {
	buttons := parseButtons(input)
	var seen [1000]bool
	var screen1, screen2, screen3 int

	for _, button1 := range buttons {
		screen1 = button1.op(0, button1.n1, button1.n2)
		res = addRes(screen1, res, &seen)

		for _, button2 := range buttons {
			screen2 = button2.op(screen1, button2.n1, button2.n2)
			res = addRes(screen2, res, &seen)

			for _, button3 := range buttons {
				screen3 = button3.op(screen2, button3.n1, button3.n2)
				res = addRes(screen3, res, &seen)
			}
		}
	}
	return
}

func parseButtons(input string) []Button {
	buttons := make([]Button, 0, 9)
	for _, button := range strings.Split(strings.Split(input, "\n")[0], " ") {
		switch button[1] {
		case '*':
			n, _ := strconv.Atoi(string(button[2]))
			buttons = append(buttons, Button{multiply, n, 0})
		case '/':
			n, _ := strconv.Atoi(string(button[2]))
			buttons = append(buttons, Button{divide, n, 0})
		case 'o':
			buttons = append(buttons, Button{octal, 0, 0})
		case 'b':
			buttons = append(buttons, Button{bksp, 0, 0})
		default:
			if button[2] == '-' {
				n1, _ := strconv.Atoi(string(button[1]))
				n2, _ := strconv.Atoi(string(button[4]))
				buttons = append(buttons, Button{replace, n1, n2})
			} else {
				n, _ := strconv.Atoi(string(button[1]))
				buttons = append(buttons, Button{appendDigit, n, 0})
			}
		}
	}
	return buttons
}

func addRes(screen, res int, seen *[1000]bool) int {
	if !seen[screen] {
		seen[screen] = true
		res += screen
	}
	return res
}

func appendDigit(screen, n, _ int) int {
	return screen*10 + n
}

func multiply(screen, n, _ int) int {
	return screen * n
}

func divide(screen, n, _ int) int {
	return screen / n
}

func replace(screen, n1, n2 int) (res int) {
	if screen == 0 {
		if n1 == 0 {
			return n2
		}
		return 0
	}

	multiplier := 1

	for screen > 0 {
		digit := screen % 10
		if digit == n1 {
			digit = n2
		}
		res += digit * multiplier
		multiplier *= 10
		screen /= 10
	}

	return
}

func octal(screen, _, _ int) (res int) {
	multiplier := 1

	for screen > 0 {
		digit := screen % 8
		res += digit * multiplier
		multiplier *= 10
		screen /= 8
	}

	return
}

func bksp(screen, _, _ int) int {
	return screen / 10
}
