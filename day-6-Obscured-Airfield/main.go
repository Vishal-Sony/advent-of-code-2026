package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func readInputFile(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(string(data), "\n")
}

func createGraph(IDConnection []string) map[int][]int {
	graph := make(map[int][]int)
	for _, connection := range IDConnection {
		elements := strings.Split(connection, "-")
		parent, err := strconv.Atoi(elements[0])
		if err != nil {
			panic(err)
		}
		children := strings.Split(elements[1], ",")
		childrenAsInt := make([]int, len(children))

		for i, childStr := range children {
			child, err := strconv.Atoi(childStr)
			if err != nil {
				panic(err)
			}
			childrenAsInt[i] = child
		}
		graph[parent] = append(graph[parent], childrenAsInt...)
		for _, child := range childrenAsInt {
			graph[child] = append(graph[child], parent)
		}
	}
	return graph
}

func peelOffEdgesAndCornersUntilOneElementRemains(graph *map[int][]int) {
	if len(*graph) == 1 {
		return
	}

	removedElements := []int{}
	for key, values := range *graph {
		if len(values) == 2 || len(values) == 3 {
			delete(*graph, key)
			removedElements = append(removedElements, key)
		}
	}

	for key, values := range *graph {
		(*graph)[key] = slices.DeleteFunc(values, func(item int) bool {
			return slices.Contains(removedElements, item)
		})
	}

	peelOffEdgesAndCornersUntilOneElementRemains(graph)
}
func main() {
	IDConnection := readInputFile("input.txt")
	graph := createGraph(IDConnection)
	peelOffEdgesAndCornersUntilOneElementRemains(&graph)
	part1Answer := slices.Collect(maps.Keys(graph))[0]
	fmt.Println("Part 1 Answer: ", part1Answer)
}
