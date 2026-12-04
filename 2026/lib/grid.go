package lib

import (
	"fmt"
	"strings"
)

func Get2DGrid(input []string) (grid [][]string) {
	for _, line := range input {
		grid = append(grid, strings.Split(line, ""))
	}
	return
}

func PrintGrid(grid [][]string) {
	for _, row := range grid {
		fmt.Println(row)
	}
}
