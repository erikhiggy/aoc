package main

import (
	"aoc2026/lib"
	"fmt"
	"strings"
)

func calc(line string, acc int) int {
	split := strings.Split(line, " ")
	split = split[2:]
	op := split[1]

	if len(split) == 3 {
		if op == "+" {
			return acc + lib.MustInt(split[2])
		} else {
			return lib.MustInt(split[0]) - acc
		}
	} else {
		greaterThanOrLessThan := split[5]
		check := lib.MustInt(split[6])
		if greaterThanOrLessThan == "<" {
			// acc < value
			if acc >= check {
				return acc
			} else {
				if op == "+" {
					return acc + lib.MustInt(split[2])
				} else {
					return lib.MustInt(split[0]) - acc
				}
			}
		} else {
			// acc > value
			if acc <= check {
				return acc
			} else {
				if op == "+" {
					return acc + lib.MustInt(split[2])
				} else {
					return lib.MustInt(split[0]) - acc
				}
			}
		}
	}
}

func main() {
	in := lib.ParseInput("input.txt")

	acc := 2026
	for _, line := range in {
		acc = calc(line, acc)
	}
	fmt.Printf("Part 1: %v\n", acc)
}
