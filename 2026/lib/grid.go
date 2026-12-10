package lib

import (
	"fmt"
	"strings"
)

func ParseGrids(lines []string) [][][]string {
	var grids [][][]string
	var block []string
	flush := func() {
		if len(block) > 0 {
			grids = append(grids, Get2DGrid(block))
			block = nil
		}
	}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		block = append(block, line)
	}
	flush()
	return grids
}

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
