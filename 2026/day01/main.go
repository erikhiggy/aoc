package main

import (
	"aoc2026/lib"
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	in := lib.ParseInput("input.txt")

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
		mostSeen *= lib.MustInt(keys[i])
		leastSeen *= lib.MustInt(keys[j])
		i++
		j--
	}

	fmt.Println("Part 1 ", mostSeen)
	fmt.Println("Part 2 ", leastSeen)
}
