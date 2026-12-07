package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func ReadFile(fileName string) string {
	currentPath, err := os.Getwd()
	check(err)

	targetFilePath := filepath.Join(currentPath, fileName)

	dat, err := os.ReadFile(targetFilePath)
	check(err)

	return string(dat)
}

func getCount(r int, c int, grid [][]string) int {
	LEN := len(grid)

	// get the max from checking the vertical & horizontal
	horiLen := LEN - c - 1
	vertiLen := LEN - r - 1
	maxLen := min(horiLen, vertiLen)

	// ready to count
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

func solve(fileName string) int {
	data := ReadFile(fileName)
	fmt.Println(data)
	fmt.Println(len(data))

	grid := [][]string{}

	strs := strings.Split(data, "\r\n")
	for _, str := range strs {
		grid = append(grid, strings.Split(str, ""))
	}

	LEN := len(grid)

	fmt.Println(grid)
	fmt.Println(LEN)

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
	solve("sample.txt") // answer = 30
	// solve("input.txt")  // answer = 290
}
