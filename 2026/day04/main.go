package main

import (
	"aoc2026/lib"
	"fmt"
	"strings"
)

func fewestRepeatingInstr(barcode string) int {
	for i := 1; i <= len(barcode); i++ {
		correct := true

		for j := 0; j < i; j++ {
			known := ""
			for k := j; k < len(barcode); k += i {
				color := string(barcode[k])
				if color == "?" {
					continue
				}
				if known == "" {
					known = color
				} else if color != known {
					correct = false
					break
				}
			}
			if !correct {
				break
			}
		}
		if correct {
			return i
		}
	}
	return 0
}

func main() {
	in := lib.ParseInput("input.txt")
	instr := 0
	for _, i := range in {
		instr += fewestRepeatingInstr(i)
	}
	fmt.Println("Part 1:", instr)

	part2In := strings.Join(in, "")
	instr = fewestRepeatingInstr(part2In)
	fmt.Println("Part 2:", instr)
}
