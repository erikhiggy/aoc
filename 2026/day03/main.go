package main

import (
	"fmt"

	"aoc2026/lib"
)

func countSquares(in []string) (int, int) {
	grid := lib.Get2DGrid(in)
	squares := 0
	rotated := 0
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

			maxL, maxR := min(len(grid[0])-1-j, len(grid)-1-i), min(j, len(grid)-1-i)
			rotated += countRotated(grid, i, j, maxL, maxR)
		}
	}
	return squares, squares + rotated
}

func countRotated(grid [][]string, row, col, maxL, maxR int) int {
	count := 0
	for r := 1; r <= maxR; r++ {
		for l := 1; l <= maxL; l++ {
			if grid[row+r][col+l] == "." {
				continue
			}

			if row+r+l <= len(grid)-1 && grid[row+r+l][col+l-r] == "#" && grid[row+l][col-r] == "#" {
				count++
			}
		}
	}
	return count
}

func main() {
	in := lib.ParseInput("input.txt")
	part1, part2 := countSquares(in)
	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
