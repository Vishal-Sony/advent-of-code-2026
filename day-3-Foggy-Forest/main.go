package main

import (
	"fmt"
	"os"
	"strings"
)

func readInputFile(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(string(data), "\n")
}

func isCoordinateWithinRange(i, j, len int) bool {
	return i >= 0 && i < len && j >= 0 && j < len
}

func checkTreeSquare(i, j, k int, treeGrid []string) bool {
	return (string(treeGrid[i][j]) == "#" && string(treeGrid[i+k][j]) == "#" && string(treeGrid[i][j+k]) == "#" && string(treeGrid[i+k][j+k]) == "#")
}

func checkRotatedTreeSquare(i, j, k, l int, treeGrid []string) bool {
	startCoordinate := string(treeGrid[i][j])
	if !isCoordinateWithinRange(i+l, j+k-l, len(treeGrid)) {
		return false
	}
	rotatedCoordinate1 := string(treeGrid[i+l][j+k-l])
	if !isCoordinateWithinRange(i+k, j+k-(2*l), len(treeGrid)) {
		return false
	}
	rotatedCoordinate2 := string(treeGrid[i+k][j+k-(2*l)])
	if !isCoordinateWithinRange(i+k-l, j-l, len(treeGrid)) {
		return false
	}
	rotatedCoordinate3 := string(treeGrid[i+k-l][j-l])
	return (startCoordinate == "#" && rotatedCoordinate1 == "#" && rotatedCoordinate2 == "#" && rotatedCoordinate3 == "#")
}

func main() {
	treeGrid := readInputFile("input.txt")

	gridWidth := len(treeGrid)

	part1Answer := 0
	for i := range gridWidth {
		for j := range gridWidth {
			for k := 1; k < gridWidth-max(i, j); k++ {
				if checkTreeSquare(i, j, k, treeGrid) {
					part1Answer++
				}
			}
		}
	}
	fmt.Println("Part 1 Answer:", part1Answer)

	part2Answer := 0
	for i := range gridWidth {
		for j := range gridWidth {
			for k := 1; k < gridWidth; k++ {
				for l := 0; l < k; l++ {
					if checkRotatedTreeSquare(i, j, k, l, treeGrid) {
						part2Answer++
					}
				}
			}
		}
	}
	fmt.Println("Part 2 Answer:", part2Answer)
}
