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

func solve(fileName string) int {
	data := ReadFile(fileName)
	data = strings.TrimSpace(data)
	fmt.Println(data)
	fmt.Println(len(data))

	const PATTERN = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
	// greedy, if 1000 step, then repeat 1000 pattern lo ,XD
	repeatedPattern := strings.Repeat(PATTERN, len(data))
	curr := 0
	step := 0

	for _, colorRune := range data {
		targetColor := string(colorRune)

		for i := curr + 1; i < len(repeatedPattern); i++ {
			currColor := string(repeatedPattern[i])
			if currColor == targetColor {
				// found
				fmt.Println(curr, string(currColor), i, string(targetColor))
				dist := i - curr
				step += dist

				curr = i
				break
			}
		}
	}
	fmt.Println("---- solved ----")
	fmt.Println(step)
	return step
}

func main() {
	solve("sample.txt") // "obbvb", answer = 16
	solve("input.txt")  // answer = 3701
}
