package main

import (
	"container/list"
	"fmt"
	"maps"
	"math"
	myutil "mycodes/util"
	"slices"
	"strconv"
	"strings"
)

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	dataArr := strings.Split(data, "\n")

	// fmt.Println(dataArr)
	// fmt.Println(len(dataArr))

	graph := make(map[int]map[int]bool)

	// make 2d graph nested hashmap
	for _, line := range dataArr {
		fmt.Println(line)
		splits := strings.Split(line, "-")
		curr, err := strconv.Atoi(splits[0])
		myutil.Check(err)

		currGraph := graph[curr]
		if currGraph == nil {
			currGraph = make(map[int]bool)
		}
		graph[curr] = currGraph

		others := strings.Split(splits[1], ",")
		for _, other := range others {
			other, err := strconv.Atoi(other)
			myutil.Check(err)
			currGraph[other] = true

			// bidirectional, add to otherNode about currNode too
			otherGraph := graph[other]
			if otherGraph == nil {
				otherGraph = make(map[int]bool)
			}
			graph[other] = otherGraph
			otherGraph[curr] = true
		}
	}

	fmt.Println(graph)
	// greedy, if at middle, must be ODD LEN and ODD WIDTH ?
	// the centre must have 4 edges
	// multi-node BFS starting from corner?
	// last node to visit = center?

	// square?
	min := slices.Min(slices.Collect(maps.Keys(graph)))
	max := slices.Max(slices.Collect(maps.Keys(graph)))
	size := math.Sqrt(float64(max))

	fmt.Println(min, max, size)
	queue := list.New()
	// pick up the 4 corners, which has only 2 edges
	for node, currGraph := range graph {
		if len(currGraph) == 2 {
			queue.PushBack(node)
		}
	}

	visited := make(map[int]bool)

	lastVisited := 0
	for queue.Len() > 0 {
		currentNode := queue.Front().Value.(int)
		queue.Remove(queue.Front())
		// fmt.Println(currentNode)
		if visited[currentNode] {
			continue
		}
		visited[currentNode] = true

		for otherNode := range graph[currentNode] {
			queue.PushBack(otherNode)
		}

		lastVisited = currentNode
	}

	fmt.Println("---- solved ----")
	fmt.Println(lastVisited)
	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	solve("sample.txt") // answer = 6
	// solve("input.txt")  // answer = 1252
}
