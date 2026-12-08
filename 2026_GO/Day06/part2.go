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

type QueueItem struct {
	r int
	c int
}

func buildGraph(dataArr []string) map[int]map[int]bool {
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
	return graph
}

func getCentre(graph map[int]map[int]bool) int {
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
	return lastVisited
}

func toKey(r int, c int) string {
	return fmt.Sprintf("%d,%d", r, c)
}

func getMostCountNode(count map[int]int) int {
	fmt.Println(count)
	max := slices.Max(slices.Collect(maps.Values(count)))
	for node := range count {
		if count[node] == max {
			// fmt.Println("returning: ", node)
			return node
		}
	}
	panic(fmt.Sprintf("not found %s"))
	return -1
}

func removeUsedNode(count map[int]int, nodeUsed map[int]bool) {
	fmt.Println(nodeUsed)
	for node := range count {
		if !nodeUsed[node] {
			continue // only for beginning first 4 cell of Centre
		}
		delete(count, node)
	}
}

func rebuildGrid(center int, graph map[int]map[int]bool, size int) [][]int {
	// fmt.Println(center, size)
	grid := make([][]int, size)
	for i := range size {
		grid[i] = make([]int, size)
	}

	half := size / 2

	potentials := make(map[string]map[int]int) // "r,c" : {11: 1, 12:2}
	potentials[toKey(half, half)] = map[int]int{center: 1}

	dirs := [4][2]int{
		{+1, 0},
		{-1, 0},
		{0, +1},
		{0, -1},
	}

	fmt.Println(potentials)
	nodeUsed := map[int]bool{}
	// BFS marking
	queue := list.New()
	queue.PushBack(QueueItem{half, half}) // mark the center

	fmt.Println("----bfs----")

	for queue.Len() > 0 {
		// fmt.Println(grid)
		nextQueue := list.New()

		qItem := queue.Front().Value.(QueueItem)
		queue.Remove(queue.Front())
		r, c := qItem.r, qItem.c

		if grid[r][c] != 0 {
			continue // already placed
		}
		fmt.Println("processing - ", r, c)

		// placing based on nodeValue with most count
		count := potentials[toKey(r, c)]
		fmt.Println("before remove", count)
		removeUsedNode(count, nodeUsed)
		fmt.Println("after remove", count)
		mostCountNode := getMostCountNode(count)
		grid[r][c] = mostCountNode
		fmt.Println(r, c, "ok", mostCountNode)

		nodeUsed[mostCountNode] = true

		// add potential to nearby
		for _, dir := range dirs {
			dr, dc := dir[0], dir[1]
			nr := r + dr
			nc := c + dc
			if nr < 0 || nc < 0 || nr == size || nc == size {
				continue
			}
			if grid[nr][nc] != 0 {
				continue // already placed
			}
			neighBourPotential := potentials[toKey(nr, nc)] // get the countmap
			if neighBourPotential == nil {
				neighBourPotential = make(map[int]int)
			}
			// fmt.Println(neighBourPotential)
			for nextNode := range graph[mostCountNode] {
				neighBourPotential[nextNode] += 1
			}
			potentials[toKey(nr, nc)] = neighBourPotential // update back countmap
			fmt.Println(nr, nc, neighBourPotential)
			nextQueue.PushBack(QueueItem{nr, nc})
		}

		queue = nextQueue
	}

	return grid
}

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	dataArr := strings.Split(data, "\n")
	graph := buildGraph(dataArr)

	fmt.Println(graph)
	// greedy, if at middle, must be ODD LEN and ODD WIDTH ?
	// the centre must have 4 edges
	// multi-node BFS starting from corner?
	// last node to visit = center?

	centre := getCentre(graph)
	fmt.Println("Centre: ", centre)

	// square
	// min := slices.Min(slices.Collect(maps.Keys(graph)))
	max := slices.Max(slices.Collect(maps.Keys(graph)))
	size := int(math.Sqrt(float64(max)))

	// fmt.Println(min, max, size)
	grid := rebuildGrid(centre, graph, size)
	fmt.Println(grid)

	fmt.Println("---- solved ----")

	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	solve("sample.txt") // answer = 6
	// solve("5x5sample.txt") // answer = 6
	// solve("input.txt") // answer = ??w
}
