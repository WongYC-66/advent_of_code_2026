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

	// GOAL : rearrange "rybryb" to "rrbbyy", bcoz it travel the furthest

	const PATTERN = "roygbv"
	// GREEDY , solve it like this rrrrrvvvvvbbbbbgggggggyyyyyyyyooooooooo
	// r -> r = 6
	// last r -> v = 5
	// v -> v = 6
	// last v -> b = 5

	chCount := make(map[string]int)
	for _, ch := range data {
		key := string(ch)
		chCount[key]++
	}

	step := ""
	step += strings.Repeat("r", chCount["r"])
	step += strings.Repeat("v", chCount["v"])
	step += strings.Repeat("b", chCount["b"])
	step += strings.Repeat("g", chCount["g"])
	step += strings.Repeat("y", chCount["y"])
	step += strings.Repeat("o", chCount["o"])

	/* with step , convert to distance
		 r v b g y o
		-----------
	r  | 6 5 4 3 2 1
	v  | 1 6 5 4 3 2
	b  | 2 1 6 5 4 3
	g  | 3 2 1 6 5 4
	y  | 4 3 2 1 6 5
	o  | 5 4 3 2 1 6
	*/

	dist := [6][6]int{
		{6, 5, 4, 3, 2, 1},
		{1, 6, 5, 4, 3, 2},
		{2, 1, 6, 5, 4, 3},
		{3, 2, 1, 6, 5, 4},
		{4, 3, 2, 1, 6, 5},
		{5, 4, 3, 2, 1, 6},
	}

	score := 0

	myPattern := "rvbgyo"
	currCh := "r"
	for _, nextCh := range step {
		rIdx := strings.Index(myPattern, currCh)
		cIdx := strings.Index(myPattern, string(nextCh))
		score += dist[rIdx][cIdx]
		currCh = string(nextCh)
	}

	fmt.Println("---- solved ----")
	fmt.Println(step)
	fmt.Println(score)
	return score
}

func main() {
	solve("sample.txt") // "rybryb", answer = 32
	solve("input.txt")  // "rrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvvbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooooo" ,
	// answer = 6091
}
