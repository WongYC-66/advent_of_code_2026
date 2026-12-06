package main

import (
	"fmt"
	myutil "mycodes/util"
	"regexp"
	"strconv"
	"strings"
)

func parseLine(line string) func(input int) int {
	line = string(line)
	regExpOption1 := regexp.MustCompile(`\[(\d)\]`)
	regExpOption2 := regexp.MustCompile(`\*(\d)`)
	regExpOption3 := regexp.MustCompile(`/(\d)`)
	regExpOption4 := regexp.MustCompile(`(\d)->(\d)`)

	// option #2
	if regExpOption2.MatchString(line) {
		matches := regExpOption2.FindStringSubmatch(line)
		multiplier, err := strconv.Atoi(matches[1])
		myutil.Check(err)
		return func(input int) int {
			fmt.Println("mutiply by", multiplier)
			input *= multiplier
			return input
		}
	}

	// option #3
	if regExpOption3.MatchString(line) {
		matches := regExpOption3.FindStringSubmatch(line)
		divisor, err := strconv.Atoi(matches[1])
		myutil.Check(err)
		return func(input int) int {
			fmt.Println("divide by", divisor)
			input /= divisor
			return input
		}
	}

	// option #4
	if regExpOption4.MatchString(line) {
		matches := regExpOption4.FindStringSubmatch(line)
		// fmt.Println(matches)
		from := matches[1]
		to := matches[2]
		return func(input int) int {
			fmt.Println(from, "====>", to)
			str := strconv.Itoa(input)
			str = strings.ReplaceAll(str, from, to)
			val, err := strconv.Atoi(str)
			myutil.Check(err)
			return val
		}
	}

	// option #5
	if line == "[oct]" {
		return func(input int) int {
			fmt.Println("to octo")
			octalStr := strconv.FormatInt(int64(input), 8)
			val, err := strconv.Atoi(octalStr)
			myutil.Check(err)
			return val
		}
	}

	// option #6
	if line == "[bksp]" {
		return func(input int) int {
			fmt.Println("backspace")
			return input / 10
		}
	}

	// option #1
	regExp1matches := regExpOption1.FindStringSubmatch(line)
	appendVal, err := strconv.Atoi(regExp1matches[1])
	myutil.Check(err)
	return func(input int) int {
		input *= 10
		input += appendVal
		return input
	}
}

func dfs2(val int, seen map[int]bool, options []func(input int) int) {
	if seen[val] {
		return
	}
	if val > 9999 {
		return
	}
	seen[val] = true

	for _, fn := range options {
		newVal := fn(val)
		dfs2(newVal, seen, options)
	}
}

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)

	dataArr := strings.Split(data, " ")
	fmt.Println(dataArr)

	options := make([]func(input int) int, 0) // all options are function
	for _, line := range dataArr {
		options = append(options, parseLine(line))
	}
	fmt.Println(options)

	seen := map[int]bool{}
	// dfs infinite times ?????
	dfs2(0, seen, options)

	res := 0
	fmt.Println(seen)
	for val := range seen {
		res += val
	}

	fmt.Println("---- solved ----")
	fmt.Println(res)
	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	// solve("sample.txt") // answer = 35332647
	solve("input.txt") // answer = 38184659
}
