package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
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

func main() {
	in := parseInput("input.txt")

	seen := make(map[string]int)

	for _, s := range in {
		seen[s]++
	}

	keys := slices.SortedFunc(maps.Keys(seen), func(a, b string) int {
		return cmp.Compare(seen[b], seen[a])
	})

	mostSeen := 1
	leastSeen := 1
	i := 0
	j := len(keys) - 1
	for i < 3 && j >= len(keys)-3 {
		mostSeen *= mustInt(keys[i])
		leastSeen *= mustInt(keys[j])
		i++
		j--
	}

	fmt.Println("Part 1 ", mostSeen)
	fmt.Println("Part 2 ", leastSeen)
}

func mustInt(s string) int {
	res, err := strconv.Atoi(s)
	if err != nil {
		panic("Could not convert string to int")
	}
	return res
}
