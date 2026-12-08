package main

import (
	"errors"
	"fmt"
	"strings"
)

func getCharFromGrid(r, c int, grid [][]string) (string, error) {
	LEN := len(grid)
	if r < 0 || c < 0 || r >= LEN || c >= LEN {
		return ".", errors.New("Out of bound")
	}
	return grid[r][c], nil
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
	data := ReadFile(fileName)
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
