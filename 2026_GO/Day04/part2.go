package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func timer(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("[%s]: %s\n", name, time.Since(start))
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

func getMinPattenLen(line string) int {

	fmt.Print(line)
	// greedy as part1 same

outer:
	for size := 1; size < len(line); size++ {
		bucket := slices.Repeat([]string{"?"}, size)
		for i := 0; i < len(line); i++ {
			ch := string(line[i])
			idx := i % size

			if ch == "?" {
				continue // ignore wildcard
			}

			if bucket[idx] != "?" {
				// has other value, must check same as curr
				if bucket[idx] != ch {
					continue outer // invalid pattern skip this size
				}
			}
			bucket[idx] = ch
			// fmt.Println(size, bucket)
		}

		// valid pattern
		fmt.Println("check", size, bucket)
		return size
	}

	return len(line)
}

func solve(fileName string) int {
	data := ReadFile(fileName)
	data = strings.ReplaceAll(data, "\n", "")

	res := getMinPattenLen(data)

	fmt.Println("---- solved ----")
	fmt.Println(res)
	return res
}

func main() {
	defer timer("runtime")()
	solve("sample2.txt") // answer = 16
	solve("input.txt")   // answer = 1520
}
