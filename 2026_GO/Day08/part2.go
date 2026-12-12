package main

import (
	"fmt"
	"math"
	myutil "mycodes/util"
	"strconv"
	"strings"
)

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	dataArr := strings.Split(data, "\n")

	fmt.Println(dataArr)
	fmt.Println(len(dataArr))

	const START_OFFSET = 100000000000000
	sequence := strings.Split(dataArr[0], ": ")[1]
	passStart := strings.Split(dataArr[1], ": ")[1]
	passLen := strings.Split(dataArr[2], ": ")[1]

	passStartInt, err := strconv.Atoi(passStart)
	myutil.Check(err)
	passLenInt, err2 := strconv.Atoi(passLen)
	myutil.Check(err2)

	passStartInt += START_OFFSET
	passEnd := passStartInt + passLenInt

	fmt.Println(sequence)
	fmt.Println(passStartInt, passEnd)

	// brute force
	arr := []string{}
	for _, ch := range sequence {
		arr = append(arr, string(ch))
	}

	fmt.Println(arr)
	lenDiff := passEnd - len(sequence)
	fmt.Println("lenDiff: ", lenDiff)
	// find how many i is needed ?  i= 1, or i = 200
	// use sequence formula
	// s = n/2 * (2a + (n - 1) d)
	// n = ??
	n := findN(float64(lenDiff), float64(1), float64(1))

	fmt.Println("Terms needed is: ", n)
	// then what ???

	fmt.Println("==== solved ====")
	res := 0
	fmt.Println(res)
	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	solve("sample.txt") // answer = edebcaac
	// solve("input.txt")  // answer = ???
}

// ai
func findN(sn, a1, d float64) float64 {
	fmt.Println(sn, a1, d)
	if d == 0 {
		return sn / a1
	}

	b := 2*a1 - d
	discriminant := b*b + 8*d*sn

	return (-b + math.Sqrt(discriminant)) / (2 * d)
}
