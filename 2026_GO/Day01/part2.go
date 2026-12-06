package main

import (
	"fmt"
	myutil "mycodes/util"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	// fmt.Print(data)

	// counting
	hashmap := make(map[int]int)

	dataArr := strings.Split(data, "\r\n")
	totalLen := len(dataArr)
	for i := 0; i < totalLen; i++ {
		// fmt.Println(strings.TrimSpace(dataArr[i]))
		v, err := strconv.Atoi(strings.TrimSpace(dataArr[i]))
		myutil.Check(err)
		fmt.Println(v)
		hashmap[v] += 1
	}

	// done counting
	fmt.Print(hashmap)

	// sort hashmap : https://www.geeksforgeeks.org/go-language/how-to-sort-golang-map-by-keys-or-values/
	keys := make([]int, 0, len(hashmap)) // declare new array slice

	for key := range hashmap {
		keys = append(keys, key)
	}

	// sort the Keys by its count value
	sort.SliceStable(keys, func(i, j int) bool {
		return hashmap[keys[i]] > hashmap[keys[j]] // sort by DESC
	})

	// REVERSE TO GET THE LEAST 3
	slices.Reverse(keys)
	fmt.Println(keys)

	Last3 := keys[0:3]
	fmt.Println(Last3)

	res := 1
	for _, k := range Last3 {
		res *= k
	}
	fmt.Println(res)
	return res
}

func main() {
	solve("sample.txt") // answer = 193050
	solve("input.txt")  // answer = 506810304
}
