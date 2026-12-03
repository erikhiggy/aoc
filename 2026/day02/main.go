package main

import (
	"aoc2026/lib"
	"cmp"
	"fmt"
	"slices"
)

func computeDist(program string) int {
	seq := "roygbv"
	tot := 0
	curr := 'r'
	// example program: obbvb
	for _, op := range []rune(program) {
		currIdx := slices.Index([]rune(seq), curr)
		opIdx := slices.Index([]rune(seq), op)

		diff := opIdx - currIdx
		// can't go backward
		if diff < 0 {
			diff += 6
		}
		if curr == op {
			diff = 6
			tot += diff
			continue
		}

		tot += diff
		curr = op
	}

	return tot
}

func computeMaxDist(program string) int {
	distFromRMap := map[rune]int{'r': 6, 'v': 5, 'b': 4, 'g': 3, 'y': 2, 'o': 1}
	asRuneSlice := []rune(program)
	slices.SortFunc(asRuneSlice, func(a, b rune) int {
		return cmp.Compare(distFromRMap[b], distFromRMap[a])
	})
	program = string(asRuneSlice)
	return computeDist(program)
}

func main() {
	in := lib.ParseInput("input.txt")
	program := in[0]
	fmt.Println("Part 1", computeDist(program))
	fmt.Println("Part 2", computeMaxDist(program))
}
