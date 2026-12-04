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

func minFitForBarcode(barcodeString string) int {
	strippedString := strings.Trim(barcodeString, "?")
	if len(strippedString) <= 1 {
		return 1
	}
	for i := range len(strippedString) {
		checkingLength := i + 1
		match := true

		for j := range checkingLength {
			checkChar := '?'
			// check every +checkingLength length if same char or '?'
			for k := j; k < len(strippedString); k += checkingLength {
				char := strippedString[k]
				if char == '?' {
					continue
				}
				if checkChar == '?' {
					checkChar = rune(char)
					continue
				}
				if char != byte(checkChar) {
					match = false
					break
				}
			}

			if !match {
				break
			}
		}

		if match {
			return checkingLength
		}
	}
	return 1
}

func main() {
	barcodeList := readInputFile("input.txt")

	part1Answer := 0
	for _, barcodeString := range barcodeList {
		part1Answer += minFitForBarcode(barcodeString)
	}
	fmt.Println("Part 1 Answer", part1Answer)

	combinedList := strings.Join(barcodeList, "")
	fmt.Println("Part 2 Answer", minFitForBarcode(combinedList))

}
