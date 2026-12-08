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

type Vector2 struct {
	src      string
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
	// AFTER FOUND OUT THE SHOVEL, REVERSE THE WAY TO GET "X"
	// PART1

	data := myutil.ReadFile(fileName)
	dataArr := strings.Split(data, "\n")

	// fmt.Println(dataArr)
	// fmt.Println(len(dataArr))

	// Topological Sort?
	// starting from end node that dont have Outgoing relationship
	// then slowly peel till shovel,

	inDegree := map[string]int{}
	nameToNode := make(map[string]Node)
	nameToVector := make(map[string][]Vector2)
	nameToBetween := make(map[string][]Between)
	graph := make(map[string][]string)
	reverseGraph := make(map[string][]string)

	addToGraph := func(src, target string) {
		g := graph[src]
		if g == nil {
			g = []string{}
		}
		g = append(g, target)
		graph[src] = g
	}

	addToReverseGraph := func(src, target string) {
		// for part2
		g := reverseGraph[src]
		if g == nil {
			g = []string{}
		}
		g = append(g, target)
		reverseGraph[src] = g
	}

	addToInDegree := func(node string, delta int) {
		if inDegree[node] == 0 {
			inDegree[node] = 0
		}
		inDegree[node] += delta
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
			addToInDegree(node, 0)
		} else if offSetRegex.MatchString(line) {
			// fmt.Println("is offset")
			matches := offSetRegex.FindStringSubmatch(line)
			target := matches[1]
			r := matches[2]
			c := matches[3]
			source := matches[4]
			parsedR, _ := strconv.ParseInt(r, 10, 0)
			parsedC, _ := strconv.ParseInt(c, 10, 0)

			addToInDegree(target, 1)
			nameToVector[source] = append(nameToVector[source], Vector2{source, target, int(parsedR), int(parsedC)})
			nameToVector[target] = append(nameToVector[source], Vector2{source, target, int(parsedR), int(parsedC)})
			addToGraph(source, target)
			addToReverseGraph(target, source)

		} else {
			// fmt.Println("is between")
			// must be between
			matches := betweenRegex.FindStringSubmatch(line)
			node := matches[1]
			source1 := matches[2]
			source2 := matches[3]

			addToInDegree(node, 2)

			nameToBetween[source1] = append(nameToBetween[source1], Between{node, source1, source2})
			nameToBetween[source2] = append(nameToBetween[source2], Between{node, source1, source2})
			nameToBetween[node] = append(nameToBetween[node], Between{node, source1, source2}) // from self to know only
			addToGraph(source1, node)
			addToGraph(source2, node)

			addToReverseGraph(node, source1)
			addToReverseGraph(node, source2)
		}
	}

	// topological sort?
	// fmt.Println(inDegree)
	// fmt.Println(nameToNode)
	// fmt.Println(nameToVector)
	// fmt.Println(nameToBetween)
	// fmt.Println(graph)

	queue := list.New()

	// from inDegree 0 first
	for node, deg := range inDegree {
		if deg == 0 {
			queue.PushBack(node)
		}
	}

	processed := map[string]bool{}

	for queue.Len() > 0 {
		// fmt.Println("---")
		node := queue.Front().Value.(string)
		queue.Remove(queue.Front())

		// fmt.Println("processing: ", node)
		if processed[node] {
			continue
		}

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

		processed[node] = true
		// check reverse for part2
		// for _, reverseNodeName := range reverseGraph[node] {
		// 	_, ok := nameToNode[reverseNodeName]
		// 	if ok {
		// 		continue // processeed, skip
		// 	}
		// // not yet processed, deduce from here // CANNOT BE DIRECT, branch out LOGIC not making sense
		// #1 could be from #1 vector
		// for _, vector := range nameToVector[node] {
		// 	if vector.nextNode == node && vector.src == reverseNodeName {
		// 		dr, dc := vector.offsetR, vector.offsetC
		// 		reverseR := currNode.r - dr
		// 		reverseC := currNode.c - dc
		// 		reverseNode := Node{reverseNodeName, reverseR, reverseC}
		// 		nameToNode[reverseNodeName] = reverseNode
		// 		queue.PushBack(reverseNodeName)
		// 		fmt.Println("Reversing to:", reverseNodeName)
		// 		break
		// 	}
		// }

		// // #2 or between relationship, must be this then
		// for _, between := range nameToBetween[reverseNodeName] {
		// 	if between.name == reverseNodeName {
		// 		fmt.Println("Checking between", between)
		// 		newNodeName := between.source1
		// 		visitedNodeName := between.source2
		// 		if inDegree[newNodeName] == 0 {
		// 			newNodeName = between.source2 // visited, then swap
		// 			visitedNodeName = between.source1
		// 		}
		// 		// unvisited node, can reverse
		// 		// currR = (A_R + B_R) / 2
		// 		visitedNode := nameToNode[visitedNodeName]
		// 		currNode := nameToNode[node]

		// 		reversedR := currNode.r*2 - visitedNode.r
		// 		reversedC := currNode.c*2 - visitedNode.c

		// 		reverseNode := Node{reverseNodeName, reversedR, reversedC}
		// 		fmt.Println("Reversing", reverseNode)
		// 		nameToNode[reverseNodeName] = reverseNode
		// 		queue.PushBack(reverseNodeName)
		// 		break
		// 	}
		// }
		// }
	}

	// Part2
	// fmt.Println(inDegree)
	// fmt.Println(nameToNode)
	// fmt.Println(nameToVector)
	// fmt.Println(nameToBetween)
	// fmt.Println(graph)
	// fmt.Println(reverseGraph)

	fmt.Println(graph["X"])
	fmt.Println(nameToNode["PTTCSG"])

	fmt.Println("==== solved ====")
	fmt.Println(reverseGraph["X"])
	xNode := nameToNode["X"]
	fmt.Printf("X AT: %d,%d\n", xNode.r, xNode.c)

	return 0
}

func main() {
	defer myutil.Timer("runtime")()
	// solve("sample.txt") // answer = N/A
	solve("input.txt") // answer = 29,-104 -WRONG
}
