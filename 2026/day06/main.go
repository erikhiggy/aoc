package main

import (
	"aoc2026/lib"
	"fmt"
	"strings"
)

func bfsDistances(start int, adjList map[int][]int) map[int]int {
	dist := map[int]int{start: 0}
	var queue lib.Queue[int]
	queue.Enqueue(start)

	for !queue.IsEmpty() {
		front, _ := queue.Dequeue()
		for _, next := range adjList[front] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[front] + 1
				queue.Enqueue(next)
			}
		}
	}

	return dist
}

func main() {
	in := lib.ParseInput("input.txt")

	adjList := make(map[int][]int)

	for _, i := range in {
		split := strings.Split(i, "-")
		for s := range strings.SplitSeq(split[1], ",") {
			asInt := lib.MustInt(split[0])
			sAsInt := lib.MustInt(s)
			adjList[asInt] = append(adjList[asInt], sAsInt)
			adjList[sAsInt] = append(adjList[sAsInt], asInt)
		}
	}

	var corners []int
	for node, neighbors := range adjList {
		if len(neighbors) == 2 {
			corners = append(corners, node)
		}
	}

	var cornerDists []map[int]int
	for _, c := range corners {
		cornerDists = append(cornerDists, bfsDistances(c, adjList))
	}

	for node := range adjList {
		if len(cornerDists) == 0 {
			break
		}

		target := cornerDists[0][node]
		correct := true
		for _, distMap := range cornerDists[1:] {
			if target != distMap[node] {
				correct = false
				break
			}
		}

		if correct {
			fmt.Printf("Part 1: %d\n", node)
			return
		}
	}
}
