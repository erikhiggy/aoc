package main

import (
	"aoc2026/lib"
	"fmt"
	"slices"
	"strings"
)

func extendSeed(seed string, pStart, pLen int) string {
	n := 1
	extended := seed
	i := 0

	for len(extended) <= pStart+pLen {
		substr := extended[i : i+n]
		asBytes := []byte(substr)
		slices.Reverse(asBytes)
		extended = extended + string(asBytes)
		fmt.Printf("extended: %v\n", extended)
		i++
		n++
	}

	return extended[pStart-1 : (pStart-1)+pLen]
}

func main() {
	in := lib.ParseInput("input.txt")
	seed := strings.TrimSpace(strings.Split(in[0], ":")[1])
	pStart := lib.MustInt(strings.TrimSpace(strings.Split(in[1], ":")[1]))
	pLen := lib.MustInt(strings.TrimSpace(strings.Split(in[2], ":")[1]))

	password := extendSeed(seed, pStart, pLen)
	fmt.Printf("Part 1: %v\n", password)
	// password = extendSeed(seed, 100000000000000+pStart, pLen)
	// fmt.Printf("Part 2: %v\n", password)
}
