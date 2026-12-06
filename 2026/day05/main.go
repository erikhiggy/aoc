package main

import (
	"aoc2026/lib"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// gets the octal representation of the decimal value, x
func oct(x int) int {
	octal := 0
	i := 0
	for x != 0 {
		remainder := x % 8
		octal += remainder * int(math.Pow10(i))
		x /= 8
		i++
	}
	return octal
}

// [a->b] given val, replaces all instances of a with b
func replaceVal(val, a, b string) string {
	return strings.ReplaceAll(val, a, b)
}

// a / b, and rounds down
func divide(a, b int) int {
	if b == 0 {
		panic("Attempt to divide by 0")
	}
	return a / b
}

// a * b
func multiply(a, b int) int {
	return a * b
}

// removes the rightmost digit
func bksp(s string) string {
	if len(s) == 1 {
		return "0"
	}
	return s[0 : len(s)-1]
}

func pressButton(button string, screenVal string) string {
	if button == "-" {
		return screenVal
	}
	if button[0] == 'o' {
		return strconv.Itoa(oct(lib.MustInt(screenVal)))
	}
	if button[0] == 'b' {
		return bksp(screenVal)
	}
	if button[0] == '*' {
		return strconv.Itoa(multiply(lib.MustInt(screenVal), lib.MustInt(button[1:])))
	}
	if button[0] == '/' {
		return strconv.Itoa(divide(lib.MustInt(screenVal), lib.MustInt(button[1:])))
	}
	if strings.Contains(button, "->") {
		return replaceVal(screenVal, string(button[0]), string(button[len(button)-1]))
	}

	if screenVal == "0" {
		return button
	}
	return screenVal + button
}

func getCombos(screenVal string, depth int, combos map[string]struct{}, buttons []string) {
	if depth == 0 {
		combos[screenVal] = struct{}{}
		return
	}

	for _, b := range buttons {
		getCombos(pressButton(b, screenVal), depth-1, combos, buttons)
	}
}

func main() {
	in := lib.ParseInput("input.txt")
	combos := make(map[string]struct{})
	buttons := strings.Split(in[0], " ")
	trimmed := make([]string, len(buttons)+1)
	for i := range len(buttons) {
		trimmed[i] = buttons[i][1 : len(buttons[i])-1]
	}
	trimmed[len(trimmed)-1] = "-"
	getCombos("0", 3, combos, trimmed)
	sum := 0
	for k, _ := range combos {
		sum += lib.MustInt(k)
	}
	fmt.Printf("Part 1: %v\n", sum)

	part2Set := make(map[string]struct{})
	search := []string{"0"}

	for len(search) > 0 {
		val := search[len(search)-1]
		search = search[0 : len(search)-1]
		for _, b := range trimmed {
			newVal := pressButton(b, val)
			_, ok := part2Set[newVal]
			if lib.MustInt(newVal) > 9999 || ok {
				continue
			}
			part2Set[newVal] = struct{}{}
			search = append(search, newVal)
		}
	}
	sum = 0
	for k, _ := range part2Set {
		sum += lib.MustInt(k)
	}
	fmt.Printf("Part 2: %v\n", sum)
}
