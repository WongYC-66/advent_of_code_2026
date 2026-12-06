package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

func getMinPattenLen(line string) int {
	// greedy
	// the max len of input line is 8 = 'xy??????'
	// pattern can only be size of
	// 1
	// 2		= 'xy'
	// 3
	// 4
	// 5
	// 6
	// 7
	// 8	// actually no need test for this, just skip and return 8

outer:
	for size := 1; size < 8; size++ {
		// create bucket of size
		// dont put '?'
		// if size = 2
		//   idx 0 = [x]
		//   idx 1 = [y]
		//   idx 2 = [z,a] // GG, definitely cannot build with len of 3 bcoz 2 chars will clash in pattern

		// if [x,y,?,?,?]  then remember the last index having character, that is the minimum len pattern

		bucket := slices.Repeat([]string{"?"}, size)

		// ??bg?v??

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
		// find the last index of non "?"
		// lastChIdx := 0
		// for idx, ch := range bucket {
		// 	if string(ch) != "?" {
		// 		lastChIdx = idx
		// 	}
		// }
		// // size = idx + 1
		// return lastChIdx + 1
	}

	return 8
}

func solve(fileName string) int {
	data := ReadFile(fileName)

	dataArr := strings.Split(data, "\n")

	res := 0
	for _, line := range dataArr {
		minPattenLen := getMinPattenLen(line)
		res += minPattenLen
	}

	fmt.Println("---- solved ----")
	fmt.Println(res)
	return res
}

func main() {
	// solve("sample1.txt") // answer = 16
	solve("input.txt") // answer = 8076
}
