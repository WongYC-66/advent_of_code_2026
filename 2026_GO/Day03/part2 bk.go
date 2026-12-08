package main

import (
	"errors"
	"fmt"
	myutil "mycodes/util"
	"strings"
)

func getCharFromGrid(r, c int, grid [][]string) (string, error) {
	LEN := len(grid)
	if r < 0 || c < 0 || r >= LEN || c >= LEN {
		return ".", errors.New("Out of bound")
	}
	return grid[r][c], nil
}

func countAsSlantedTopLeft(r, c int, grid [][]string) int {
	LEN := len(grid)
	count := 0

	// # r,c as TopLeft

outerloop:
	for len := 3; len <= LEN; len++ {
		for longer := (len / 2) + 1; longer < len; longer++ {
			shorter := len - longer // 3 - 2 = 1

			// bottomLeft
			botLeftR := r + longer
			botLeftC := c - shorter

			topRightR := r + shorter
			topRightC := c + longer

			botRightR := botLeftR + shorter
			botRightC := botLeftC + longer

			topLeft, err1 := getCharFromGrid(r, c, grid)
			botLeft, err2 := getCharFromGrid(botLeftR, botLeftC, grid)
			topRight, err3 := getCharFromGrid(topRightR, topRightC, grid)
			botRight, err4 := getCharFromGrid(botRightR, botRightC, grid)

			if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
				continue outerloop
			}

			str := topLeft + botLeft + topRight + botRight
			if str == "####" {
				// fmt.Println("found slantedAsTopLeft")
				count += 1
			}
		}
	}
	fmt.Println("TotalSlantedAsTopLeft: ", count)
	return count
}

func countAsSlantedTopRight(r, c int, grid [][]string) int {
	LEN := len(grid)
	count := 0

	// # r,c as TopRight

outerloop:
	for len := 3; len <= LEN; len++ {
		for longer := (len / 2) + 1; longer < len; longer++ {
			shorter := len - longer // 3 - 2 = 1

			topLeftR := r + shorter
			topLeftC := c - longer

			botRightR := r + longer
			botRightC := c + shorter

			botLeftR := r + longer
			botLeftC := c + shorter

			topLeft, err1 := getCharFromGrid(topLeftR, topLeftC, grid)
			botLeft, err2 := getCharFromGrid(botLeftR, botLeftC, grid)
			topRight, err3 := getCharFromGrid(r, c, grid)
			botRight, err4 := getCharFromGrid(botRightR, botRightC, grid)

			if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
				continue outerloop
			}

			str := topLeft + botLeft + topRight + botRight
			if str == "####" {
				// fmt.Println("found slantedAsTopLeft")
				count += 1
			}
		}
	}
	fmt.Println("TotalSlantedAsTopRight: ", count)
	return count
}

func countDiamond(r, c int, grid [][]string) int {
	LEN := len(grid)
	count := 0
	dirs := [4][2]int{
		{+1, 0},
		{-1, 0},
		{0, +1},
		{0, -1},
	}

outerloop:
	for i := 1; i <= LEN; i++ {
		centerR := r + 1
		centerC := c
		str := ""
		for _, dir := range dirs {
			dr := dir[0]
			dc := dir[1]
			nR := centerR + dr
			nC := centerC + dc
			if nR < 0 || nC < 0 || nR == LEN || nC == LEN {
				// cannot form anymore break simulation
				break outerloop
			}
		}
		// can form , check
		if str == "####" {
			count += 1
		}
	}
	fmt.Println("TotalDiamond: ", count)
	return count
}

func countNormalSq(r, c int, grid [][]string) int {
	LEN := len(grid)

	// get the max from checking the vertical & horizontal
	horiLen := LEN - c - 1
	vertiLen := LEN - r - 1
	maxLen := min(horiLen, vertiLen)

	count := 0
	for i := 1; i <= maxLen; i++ {
		topLeft := grid[r][c]
		topRight := grid[r][c+i]
		botLeft := grid[r+i][c]
		botRight := grid[r+i][c+i]
		if topLeft+topRight+botLeft+botRight == "####" {
			count += 1
		}
	}
	return count
}

func getCount(r int, c int, grid [][]string) int {
	count := 0
	// count += countNormalSq(r, c, grid)
	count += countDiamond(r, c, grid)
	count += countSlantedDiamond(r, c, grid)
	// count += countAsSlantedTopLeft(r, c, grid)
	// count += countAsSlantedTopRight(r, c, grid)

	return count
}

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	fmt.Println(data)
	// fmt.Println(len(data))

	grid := [][]string{}

	strs := strings.Split(data, "\r\n")
	for _, str := range strs {
		grid = append(grid, strings.Split(str, ""))
	}

	LEN := len(grid)

	// fmt.Println(grid)
	// fmt.Println(LEN)

	res := 0

	for r := 0; r < LEN-1; r++ {
		for c := 0; c < LEN-1; c++ {
			if grid[r][c] != "#" {
				continue
			}
			res += getCount(r, c, grid)
		}
	}

	fmt.Println("======= solved =======")
	fmt.Println(res)
	return res
}

func main() {
	solve("sample.txt") // answer = 6
	// solve("input.txt")  // answer = 290
}
