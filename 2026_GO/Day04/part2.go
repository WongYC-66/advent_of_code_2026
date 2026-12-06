package main

import (
	"fmt"
	myutil "mycodes/util"
	"slices"
	"strings"
)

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
	data := myutil.ReadFile(fileName)
	data = strings.ReplaceAll(data, "\n", "")

	res := getMinPattenLen(data)

	fmt.Println("---- solved ----")
	fmt.Println(res)
	return res
}

func main() {
	defer myutil.Timer("runtime")()
	solve("sample2.txt") // answer = 16
	solve("input.txt")   // answer = 1520
}
