package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	idArray := strings.Split(string(data), "\n")
	idMap := make(map[string]int)
	for _, id := range idArray {
		idMap[id]++
	}

	keys := slices.Collect(maps.Keys(idMap))
	slices.SortFunc(keys, func(a, b string) int {
		return idMap[b] - idMap[a]
	})

	if len(keys) < 3 {
		fmt.Println("Not enough entries")
		return
	}

	ans := 1

	for i := range 3 {
		val, err := strconv.Atoi(keys[i])
		if err != nil {
			panic(err)
		}
		ans *= val
	}

	fmt.Println("Answer:", ans)
}
