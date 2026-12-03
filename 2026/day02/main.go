package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
)

func parseInput(fileName string) []string {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading file: %s", err)
	}
	return lines
}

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
	in := parseInput("input.txt")
	program := in[0]
	fmt.Println("Part 1", computeDist(program))
	fmt.Println("Part 2", computeMaxDist(program))
}
