package main

import (
	"errors"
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

func findProductOfTopK(idArray []string, k int, compare func(a, b int) int) (int, error) {
	idMap := make(map[string]int)
	for _, id := range idArray {
		idMap[id]++
	}

	keys := slices.Collect(maps.Keys(idMap))
	slices.SortFunc(keys, func(a, b string) int {
		return compare(idMap[a], idMap[b])
	})

	if len(keys) < k {
		return 0, errors.New("Not enough entries")
	}

	ans := 1

	for i := range k {
		val, err := strconv.Atoi(keys[i])
		if err != nil {
			return 0, err
		}
		ans *= val
	}

	return ans, nil
}

func main() {
	idArray := readInputFile("input.txt")

	part1Answer, err1 := findProductOfTopK(idArray, 3, func(a, b int) int {
		return b - a
	})

	part2Answer, err2 := findProductOfTopK(idArray, 3, func(a, b int) int {
		return a - b
	})

	if err := errors.Join(err1, err2); err != nil {
		panic(err)
	}

	fmt.Println("Answer for part 1:", part1Answer)
	fmt.Println("Answer for part 2:", part2Answer)

}
