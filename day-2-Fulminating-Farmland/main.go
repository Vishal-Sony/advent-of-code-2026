package main

import (
	"fmt"
	"os"
	"strings"
)

func readInputFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func getDistance(from, to byte, track string) int {
	fromIdx, toIdx := strings.IndexByte(track, from), strings.IndexByte(track, to)
	if fromIdx < 0 || toIdx < 0 {
		panic(fmt.Sprintf("unknown colour %q or %q", from, to))
	}
	n := len(track)
	if d := (toIdx - fromIdx + n) % n; d > 0 {
		return d
	}
	return n
}

func findFarthestAvailable(from byte, track string, counts map[byte]int) (byte, int) {
	n := len(track)
	cur := strings.IndexByte(track, from)
	if cur < 0 {
		panic(fmt.Sprintf("unknown colour %q", from))
	}
	for back := range n {
		next := track[(cur-back+n)%n]
		if counts[next] > 0 {
			return next, n - back
		}
	}
	panic("no colour left to visit")
}

func main() {
	repeatingTrack := "roygbv"
	input := strings.TrimSpace(readInputFile("input.txt"))

	roboPosition, distanceTraveledPart1 := byte('r'), 0

	for i := range len(input) {
		distanceTraveledPart1 += getDistance(roboPosition, input[i], repeatingTrack)
		roboPosition = input[i]
	}

	fmt.Println("Part 1: ", distanceTraveledPart1)

	counts := make(map[byte]int)
	for i := range len(input) {
		counts[input[i]]++
	}

	roboPosition, distanceTraveledPart2 := byte('r'), 0
	for range len(input) {
		next, distance := findFarthestAvailable(roboPosition, repeatingTrack, counts)
		distanceTraveledPart2 += distance
		counts[next]--
		roboPosition = next
	}
	fmt.Println("Part 2: ", distanceTraveledPart2)
}
