package main

import (
	"aoc2026/lib"
	"fmt"
	"strings"
)

type Data struct {
	kind string
	x    int
	y    int
	ref1 string
	ref2 string
}

func main() {
	in := lib.ParseInput("input.txt")

	instrMap := make(map[string]Data)
	for _, instr := range in {
		split := strings.Split(instr, " ")
		switch split[2] {
		case "at":
			coords := strings.Split(split[3], ",")
			x := lib.MustInt(coords[0])
			y := lib.MustInt(coords[1])
			instrMap[split[0]] = Data{
				kind: "at",
				x:    x,
				y:    y,
			}
		case "between":
			instrMap[split[0]] = Data{
				kind: "between",
				ref1: split[3],
				ref2: split[5],
			}
		default: // from
			coords := strings.Split(split[2], ",")
			x := lib.MustInt(coords[0])
			y := lib.MustInt(coords[1])
			instrMap[split[0]] = Data{
				kind: "from",
				x:    x,
				y:    y,
				ref1: split[4],
			}
		}
	}

	stack := []string{"SHOVEL"}
	for len(stack) > 0 {
		top := stack[len(stack)-1]

		switch instrMap[top].kind {
		case "at":
		case "between":
			if instrMap[instrMap[top].ref1].kind != "at" {
				stack = append(stack, instrMap[top].ref1)
			}
			if instrMap[instrMap[top].ref2].kind != "at" {
				stack = append(stack, instrMap[top].ref2)
			}

			if instrMap[instrMap[top].ref1].kind == "at" && instrMap[instrMap[top].ref2].kind == "at" {
				if e, ok := instrMap[top]; ok {
					x := (instrMap[instrMap[top].ref1].x + instrMap[instrMap[top].ref2].x) / 2
					y := (instrMap[instrMap[top].ref1].y + instrMap[instrMap[top].ref2].y) / 2
					e.kind = "at"
					e.x = x
					e.y = y
					instrMap[top] = e
				}
				stack = stack[0 : len(stack)-1]
			}
		case "from":
			if instrMap[instrMap[top].ref1].kind != "at" {
				stack = append(stack, instrMap[top].ref1)
			} else {
				if e, ok := instrMap[top]; ok {
					x := e.x + instrMap[instrMap[top].ref1].x
					y := e.y + instrMap[instrMap[top].ref1].y
					e.kind = "at"
					e.x = x
					e.y = y
					instrMap[top] = e
				}
				stack = stack[0 : len(stack)-1]
			}
		}
	}

	fmt.Printf("Part 1: %d,%d\n", instrMap["SHOVEL"].x, instrMap["SHOVEL"].y)
}
