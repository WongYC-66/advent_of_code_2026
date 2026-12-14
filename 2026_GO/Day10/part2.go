package main

import (
	"container/list"
	"fmt"
	myutil "mycodes/util"
	"strings"
)

type Grid struct {
	grid [][]string
}

type Point struct {
	r    int
	c    int
	step int
}

func printGrid(grid [][]string) {
	for _, row := range grid {
		fmt.Println(row)
	}
}

func findSteps(grid [][]string) int {
	fmt.Println("---")
	printGrid(grid)

	q := list.New() //

	// multisource BFS lo , if visited then stop
	for r, row := range grid {
		for c, cell := range row {
			if cell == "@" {
				q.PushBack(Point{r, c, 0})
			}
		}
	}

	dirs := [4][2]int{
		{+1, 0},
		{-1, 0},
		{0, +1},
		{0, -1},
	}

	steps := 0
	for q.Len() > 0 {
		point := q.Front().Value.(Point)
		q.Remove(q.Front())

		r, c, step := point.r, point.c, point.step
		ch := grid[r][c]
		if ch == "S" {
			steps += step
			continue
		}
		if ch == "#" {
			continue // already visited
		}
		grid[r][c] = "#" // mark as visited

		// bfs
		for _, dir := range dirs {
			dr, dc := dir[0], dir[1]
			nR, nC := r+dr, c+dc
			q.PushBack(Point{nR, nC, step + 1})
		}
	}
	return steps
}

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	dataArr := strings.Split(data, "\n")

	// fmt.Println(dataArr)
	// fmt.Println(len(dataArr))

	gridList := list.New()

	// Split each map to 1 grid item
	currGrid := Grid{make([][]string, 0)}
	for _, line := range dataArr {
		// fmt.Println(line)
		if line == "" {
			gridList.PushBack(currGrid)
			// printGrid(currGrid.grid)
			currGrid = Grid{make([][]string, 0)}
			continue
		}
		subGrid := strings.Split(string(line), "")
		currGrid.grid = append(currGrid.grid, subGrid)
	}

	fmt.Println(gridList.Len())

	res := 1
	// solve grid 1 by 1

	for currGrid := gridList.Front(); currGrid != nil; currGrid = currGrid.Next() {
		res *= findSteps(currGrid.Value.(Grid).grid)
	}

	fmt.Println("==== solved ====")
	fmt.Println(res)
	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	solve("sample.txt") // answer = 48384
	solve("input.txt")  // answer = 42378592256
}
