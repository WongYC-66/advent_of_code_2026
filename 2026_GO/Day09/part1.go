package main

import (
	"fmt"
	myutil "mycodes/util"
	"slices"
	"strings"
)

var topPipeOpts = []string{"|", "F", "7"}
var botPipeOpts = []string{"|", "L", "J"}
var leftPipeOpts = []string{"-", "L", "F"}
var rightPipeOpts = []string{"-", "7", "J"}

var topBlockOpts = []string{"#", "-", "L", "J"}
var botBlockOpts = []string{"#", "-", "F", "7"}
var leftBlockOpts = []string{"#", "|", "7", "J"}
var rightBlockOpts = []string{"#", "|", "F", "L"}

const DR_MULTIPLIER = 1
const DC_MULTIPLIER = 1000

func update(grid [][]string) bool {
	gotUpdated := false
	M := len(grid)
	N := len(grid[0])
	// fmt.Println("MAX R:", M-1)
	// fmt.Println("MAX C:", N-1)

	for r, row := range grid {
		for c, cell := range row {
			// fmt.Println(r, c, cell)
			if cell != "." || cell == "#" {
				continue
			}

			topCell := "#"
			botCell := "#"
			leftCell := "#"
			rightCell := "#"
			if r > 0 {
				topCell = grid[r-1][c]
			}
			if r < M-1 {
				botCell = grid[r+1][c]
			}
			if c > 0 {
				leftCell = grid[r][c-1]
			}
			if c < N-1 {
				rightCell = grid[r][c+1]
			}

			// check got 2 neighbor pipe first
			isTopPipe := slices.Contains(topPipeOpts, topCell)
			isBotPipe := slices.Contains(botPipeOpts, botCell)
			isLeftPipe := slices.Contains(leftPipeOpts, leftCell)
			isRightPipe := slices.Contains(rightPipeOpts, rightCell)

			if isTopPipe {
				if isBotPipe {
					grid[r][c] = "|"
					gotUpdated = true
				}
				if isLeftPipe {
					grid[r][c] = "J"
					gotUpdated = true
				}
				if isRightPipe {
					grid[r][c] = "L"
					gotUpdated = true
				}
				if gotUpdated {
					continue // skip remaining
				}
			}
			if isBotPipe {
				if isLeftPipe {
					grid[r][c] = "7"
					gotUpdated = true
				}
				if isRightPipe {
					grid[r][c] = "F"
					gotUpdated = true
				}
				if gotUpdated {
					continue // skip remaining
				}
			}
			if isLeftPipe {
				if isRightPipe {
					grid[r][c] = "-"
					gotUpdated = true
				}
				if gotUpdated {
					continue // skip remaining
				}
			}

			// check block then
			isTopBlocked := slices.Contains(topBlockOpts, topCell)
			isBotBlocked := slices.Contains(botBlockOpts, botCell)
			isLeftBlocked := slices.Contains(leftBlockOpts, leftCell)
			isRightBlocked := slices.Contains(rightBlockOpts, rightCell)

			if isTopBlocked {
				if isBotBlocked {
					grid[r][c] = "-"
					gotUpdated = true
				}
				if isLeftBlocked {
					grid[r][c] = "F"
					gotUpdated = true
				}
				if isRightBlocked {
					grid[r][c] = "7"
					gotUpdated = true
				}
				if gotUpdated {
					continue // skip remaining
				}
			}
			if isBotBlocked {
				if isLeftBlocked {
					grid[r][c] = "L"
					gotUpdated = true
				}
				if isRightBlocked {
					grid[r][c] = "J"
					gotUpdated = true
				}
				if gotUpdated {
					continue // skip remaining
				}
			}
			if isLeftBlocked {
				if isRightBlocked {
					grid[r][c] = "|"
					gotUpdated = true
				}
				if gotUpdated {
					continue // skip remaining
				}
			}
		}
	}
	return gotUpdated
}

func printGrid(grid [][]string) {
	for _, row := range grid {
		fmt.Println(row)
	}
}

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	dataArr := strings.Split(data, "\n")

	// fmt.Println(dataArr)
	// fmt.Println(len(dataArr))

	grid := make([][]string, 0)
	for _, line := range dataArr {
		// fmt.Println(line)
		subGrid := strings.Split(string(line), "")
		grid = append(grid, subGrid)
	}

	printGrid(grid)

	needUpdate := true
	for needUpdate == true {
		needUpdate = update(grid)
		// printGrid(grid)
		// fmt.Println("---")
	}

	// grid solved
	// count score now
	scores := map[string]int{
		"|": 2,
		"-": 3,
		"F": 5,
		"7": 7,
		"L": 11,
		"J": 13,
	}

	res := 0

	for r, row := range grid {
		for c, cell := range row {
			if cell == "." || cell == "#" {
				continue
			}
			mutiplier := (1 + r*DR_MULTIPLIER + c*DC_MULTIPLIER)
			score := scores[cell] * mutiplier
			res += score
		}
	}

	fmt.Println("==== solved ====")
	fmt.Println(res)
	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	// solve("sample.txt") // answer = 290521
	solve("input.txt") // answer = 8039704492
}
