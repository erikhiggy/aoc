package main

import (
	"aoc2026/lib"
	"fmt"
	"slices"
)

type Node struct {
	x int
	y int
}

func findSingleShortestPath(grid [][]string, start Node, claimed map[Node]bool) []Node {
	dirs := []Node{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	var queue lib.Queue[Node]
	parent := map[Node]Node{start: {-1, -1}}
	sentinel := Node{-1, -1}

	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == "@" {
				queue.Enqueue(start)
				parent[start] = sentinel
			}
		}
	}

	for !queue.IsEmpty() {
		head, _ := queue.Dequeue()

		if grid[head.x][head.y] == "S" && !claimed[head] {
			claimed[head] = true
			var path []Node
			for h := head; h != sentinel; h = parent[h] {
				path = append(path, h)
			}
			slices.Reverse(path)
			return path
		}

		for _, d := range dirs {
			next := Node{x: head.x + d.x, y: head.y + d.y}

			if next.x >= 0 && next.x < len(grid) &&
				next.y >= 0 && next.y < len(grid[0]) &&
				grid[next.x][next.y] != "#" {
				if _, ok := parent[next]; !ok {
					parent[next] = head
					queue.Enqueue(next)
				}
			}

		}
	}
	return nil
}

func findUniqueShortestPaths(grid [][]string) [][]Node {
	var srcs []Node
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == "@" {
				srcs = append(srcs, Node{i, j})
			}
		}
	}

	claimedPath := make(map[Node]bool)
	var paths [][]Node

	for _, s := range srcs {
		path := findSingleShortestPath(grid, s, claimedPath)
		if path != nil {
			paths = append(paths, path)
		}
	}

	return paths
}

func sumPaths(paths [][]Node) int {
	sum := 0
	for _, path := range paths {
		sum += len(path) - 1
	}
	return sum
}

func main() {
	in := lib.ParseInput("input.txt")
	grids := lib.ParseGrids(in)

	var paths [][][]Node
	for _, grid := range grids {
		paths = append(paths, findUniqueShortestPaths(grid))
	}

	var sums []int
	for _, p := range paths {
		sums = append(sums, sumPaths(p))
	}

	product := 1
	for _, s := range sums {
		product *= s
	}
	fmt.Printf("Part 1: %v\n", product)
}
