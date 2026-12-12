package main

import (
	"container/list"
	"fmt"
	myutil "mycodes/util"
	"strconv"
	"strings"
)

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	dataArr := strings.Split(data, "\n")

	fmt.Println(dataArr)
	fmt.Println(len(dataArr))

	sequence := strings.Split(dataArr[0], ": ")[1]
	passStart := strings.Split(dataArr[1], ": ")[1]
	passLen := strings.Split(dataArr[2], ": ")[1]

	passStartInt, err := strconv.Atoi(passStart)
	myutil.Check(err)
	passLenInt, err2 := strconv.Atoi(passLen)
	myutil.Check(err2)
	passEnd := passStartInt + passLenInt

	fmt.Println(sequence)
	fmt.Println(passStartInt, passEnd)

	// brute force
	arr := []string{}
	for _, ch := range sequence {
		arr = append(arr, string(ch))
	}

	fmt.Println(arr)

	i := 0
	for len(arr) < passEnd {
		stack := list.New()
		for j := i; j < i+(i+1); j++ {
			// stack = append(stack, arr[j])
			stack.PushBack(arr[j])
		}
		// reverse and append lo
		for stack.Len() > 0 {
			last := stack.Back()
			stack.Remove(last)
			arr = append(arr, last.Value.(string))
		}
		i += 1
	}

	finalStr := strings.Join(arr, "")
	fmt.Println(finalStr)

	fmt.Println("==== solved ====")
	res := finalStr[passStartInt-1 : passEnd-1]
	fmt.Println(res)
	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	// solve("sample.txt") // answer = dceacbed
	solve("input.txt") // answer = vtrkcgftvskcvtrk
}
