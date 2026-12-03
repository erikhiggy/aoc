package main

import (
	"fmt"

	"aoc2026/lib"
)

func countSquares(in []string) int {
	grid := lib.Get2DGrid(in)
	squares := 0
	for i := range grid {
		for j, c := range grid[i] {
			if c == "." {
				continue
			}

			// we found a square
			rowLenFromSquare := len(grid) - 1 - i
			colLenFromSquare := len(grid[i]) - 1 - j
			longestSide := min(rowLenFromSquare, colLenFromSquare)
			for k := range longestSide {
				l := k + 1
				if grid[i][j+l] == "." {
					continue
				}

				if grid[i+l][j] == "#" && grid[i+l][j+l] == "#" {
					squares++
				}
			}
		}
	}
	return squares
}

func main() {
	in := lib.ParseInput("input.txt")
	fmt.Println("Part 1:", countSquares(in))
}
