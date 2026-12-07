package main

import (
	"aoc2026/lib"
	"fmt"
	"strings"
)

func main() {
	in := lib.ParseInput("input.txt")

	adjList := make(map[string][]string)

	for _, i := range in {
		split := strings.Split(i, "-")
		for s := range strings.SplitSeq(split[1], ",") {
			adjList[split[0]] = append(adjList[split[0]], s)
			adjList[s] = append(adjList[s], split[0])
		}
	}

	res := ""
	for k, v := range adjList {
		if len(v) != 4 {
			continue
		}

		stack := []string{k}
		visited := make(map[string]struct{})
		ct := 0
		depth := []int{-1, 0, 0, 0}
		for len(stack) != 0 {
			top := stack[len(stack)-1]
			depth[ct]++
			visited[top] = struct{}{}

			stack = stack[0 : len(stack)-1]
			neighbors := adjList[top]

			if len(neighbors) != 4 {
				// we have reached a side of the grid.
				// reset the stack to the next dir.
				stack = stack[0 : 3-ct]
				clear(visited)
				visited[k] = struct{}{}
				ct++
				continue
			}

			for _, n := range neighbors {
				if _, ok := visited[n]; !ok {
					stack = append(stack, n)
				}
			}
		}
		first := depth[0]
		correct := true
		for _, d := range depth[1:] {
			if first != d {
				correct = false
			}
		}
		if correct {
			fmt.Printf("depth: %v\n", depth)
			res = k
			break
		}
	}

	fmt.Printf("Part 1: %v\n", res)
}

/*

1--2--3--4--9--6--7--8--9
|  |  |  |  |  |  |  |  |
6--7--8--9--1--1--2--3--4
|  |  |  |  |  |  |  |  |
2--3--4--5--6--6--5--4--3
|  |	|	 |	|	 |	|	 |  |
1--5--3--4--5--8--7--8--9
|  |  |  |  |  |  |  |  |
1--2--3--4--M--6--7--8--9
|  |  |  |  |  |  |  |  |
1--2--3--4--7--6--7--8--9
|  |  |  |  |  |  |  |  |
1--2--3--4--5--6--7--8--9
|  |  |  |  |  |  |  |  |
1--2--3--4--5--6--7--8--9
|  |  |  |  |  |  |  |  |
1--2--3--4--5--6--7--8--9

*/
