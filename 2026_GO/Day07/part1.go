package main

import (
	"container/list"
	"fmt"
	myutil "mycodes/util"
	"regexp"
	"strconv"
	"strings"
)

type Node struct {
	name string
	r    int
	c    int
}

type Vector struct {
	nextNode string
	offsetR  int
	offsetC  int
}

type Between struct {
	name    string
	source1 string
	source2 string
}

func solve(fileName string) int {
	data := myutil.ReadFile(fileName)
	dataArr := strings.Split(data, "\n")

	// fmt.Println(dataArr)
	// fmt.Println(len(dataArr))

	// Topological Sort?
	// starting from end node that dont have Outgoing relationship
	// then slowly peel till shovel,

	inDegree := map[string]int{}
	nameToNode := make(map[string]Node)
	nameToVector := make(map[string][]Vector)
	nameToBetween := make(map[string][]Between)
	graph := make(map[string][]string)

	addToGraph := func(src, target string) {
		g := graph[src]
		if g == nil {
			g = []string{}
		}
		g = append(g, target)
		graph[src] = g
	}

	// A is at 10606,13707
	coordRegex := regexp.MustCompile(`(.+) is at (\+?-?\d+),(\+?-?\d+)`)
	// B is +17,-161 from A
	offSetRegex := regexp.MustCompile(`(.+) is (\+?-?\d+),(\+?-?\d+) from (.+)`)
	// D is between E and B
	betweenRegex := regexp.MustCompile(`(.+) is between (.+) and (.+)`)
	for _, line := range dataArr {
		// fmt.Println(line)
		if coordRegex.MatchString(line) {
			// fmt.Println("is coord")
			matches := coordRegex.FindStringSubmatch(line)
			node := matches[1]
			r := matches[2]
			c := matches[3]
			parsedR, _ := strconv.ParseInt(r, 10, 0)
			parsedC, _ := strconv.ParseInt(c, 10, 0)
			nameToNode[node] = Node{node, int(parsedR), int(parsedC)}
			inDegree[node] = 0
		} else if offSetRegex.MatchString(line) {
			// fmt.Println("is offset")
			matches := offSetRegex.FindStringSubmatch(line)
			target := matches[1]
			r := matches[2]
			c := matches[3]
			source := matches[4]
			parsedR, _ := strconv.ParseInt(r, 10, 0)
			parsedC, _ := strconv.ParseInt(c, 10, 0)

			inDegree[target] += 1
			nameToVector[source] = append(nameToVector[source], Vector{target, int(parsedR), int(parsedC)})
			addToGraph(source, target)

		} else {
			// fmt.Println("is between")
			// must be between
			matches := betweenRegex.FindStringSubmatch(line)
			node := matches[1]
			source1 := matches[2]
			source2 := matches[3]

			inDegree[node] += 2

			nameToBetween[source1] = append(nameToBetween[source1], Between{node, source1, source2})
			nameToBetween[source2] = append(nameToBetween[source2], Between{node, source1, source2})
			nameToBetween[node] = append(nameToBetween[node], Between{node, source1, source2}) // from self to know only
			addToGraph(source1, node)
			addToGraph(source2, node)
		}
	}

	// topological sort?
	// fmt.Println(inDegree)
	// fmt.Println(nameToNode)
	// fmt.Println(nameToVector)
	// fmt.Println(nameToBetween)
	// fmt.Println(graph)
	// continue here

	queue := list.New()

	// from inDegree 0 first
	for node, deg := range inDegree {
		if deg == 0 {
			queue.PushBack(node)
		}
	}

	for queue.Len() > 0 {
		fmt.Println("---")
		node := queue.Front().Value.(string)
		queue.Remove(queue.Front())

		fmt.Println("processing: ", node)

		currNode, ok := nameToNode[node]

		// only when curr dont have node , then must be between
		if !ok {
			// find currNode between to deduce the coord
			for _, between := range nameToBetween[node] {
				target := between.name
				if target != node {
					continue
				}
				// found
				source1, source2 := between.source1, between.source2
				source1Node, source2Node := nameToNode[source1], nameToNode[source2]
				r := (source1Node.r + source2Node.r) / 2
				c := (source1Node.c + source2Node.c) / 2
				currNode = Node{node, r, c}
				nameToNode[node] = currNode
				// fmt.Println(currNode)
				break
			}
		}
		r, c := currNode.r, currNode.c

		// handle vectors
		for _, vector := range nameToVector[node] {
			target, dr, dc := vector.nextNode, vector.offsetR, vector.offsetC
			targetR, targetC := r+dr, c+dc
			nameToNode[target] = Node{target, targetR, targetC}
			inDegree[target] -= 1
		}

		// handle betweens inDegree only, bcoz 2nd source2 might not have things done yet
		for _, between := range nameToBetween[node] {
			target := between.name
			inDegree[target] -= 1
		}

		// check graph
		for _, next := range graph[node] {
			if inDegree[next] == 0 {
				queue.PushBack(next)
			}
		}
	}

	fmt.Println("==== solved ====")
	// fmt.Println(nameToNode)
	shovelNode := nameToNode["SHOVEL"]
	fmt.Printf("SHOVEL AT: %d,%d\n", shovelNode.r, shovelNode.c)

	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	// solve("sample.txt") // answer = 10185,13797
	solve("input.txt") // answer = 18916,12073
}
