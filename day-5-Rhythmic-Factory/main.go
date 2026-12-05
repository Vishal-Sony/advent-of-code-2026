package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func readInputFile(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(string(data), " ")
}

func applyOperation(currentValue int, index int, buttonList []string) int {
	if index == -1 || buttonList[index][0] != '[' || buttonList[index][len(buttonList[index])-1] != ']' {
		return currentValue
	}

	strippedValue := buttonList[index][1 : len(buttonList[index])-1]
	if len(strippedValue) == 1 {
		return currentValue*10 + int(strippedValue[0]-'0')
	}
	if strippedValue[0] == '*' {
		return currentValue * int(strippedValue[1]-'0')
	}

	if strippedValue[0] == '/' {
		return currentValue / int(strippedValue[1]-'0')
	}

	if strippedValue[1] == '-' && strippedValue[2] == '>' {
		replacedstring, error := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(currentValue), string(strippedValue[0]), string(strippedValue[3])))
		if error != nil {
			panic(error)
		}
		return replacedstring
	}
	if strippedValue == "oct" {
		octalValue, err := strconv.Atoi(strconv.FormatInt(int64(currentValue), 8))
		if err != nil {
			panic(err)
		}
		return octalValue
	}

	if strippedValue == "bksp" {
		return currentValue / 10
	}

	panic("Unknown operation")
}

func sumUniqueSequencesMaxNElements(buttons []string, n int, curSequence []string, part1Answer *int, occuranceMap *map[int]int) {
	localOperatedValue := 0

	for val := range curSequence {
		localOperatedValue = applyOperation(localOperatedValue, val, curSequence)
	}
	if (*occuranceMap)[localOperatedValue] == 0 {
		*part1Answer += localOperatedValue
		(*occuranceMap)[localOperatedValue]++
	}

	if len(curSequence) == n {
		return
	}
	for _, button := range buttons {
		sumUniqueSequencesMaxNElements(buttons, n, append(curSequence, button), part1Answer, occuranceMap)
	}
}

func sumUniqueSequencesMaxNInValue(buttons []string, n int, curSequence []string, part2Answer *int, occuranceMap *map[int]int) {
	localOperatedValue := 0

	for val := range curSequence {
		localOperatedValue = applyOperation(localOperatedValue, val, curSequence)
	}

	if (*occuranceMap)[localOperatedValue] == 0 && localOperatedValue < n {
		*part2Answer += localOperatedValue
		(*occuranceMap)[localOperatedValue]++
	} else {
		return
	}

	for _, button := range buttons {
		sumUniqueSequencesMaxNInValue(buttons, n, append(curSequence, button), part2Answer, occuranceMap)
	}
}
func main() {
	buttons := readInputFile("input.txt")

	part1Answer := 0
	occuranceMap1 := make(map[int]int)
	sumUniqueSequencesMaxNElements(buttons, 3, nil, &part1Answer, &occuranceMap1)
	fmt.Println("Part 1 Answer", part1Answer)

	part2Answer := 0
	occuranceMap2 := make(map[int]int)
	maxNumber := int(math.Pow(10, float64(4)))

	sumUniqueSequencesMaxNInValue(buttons, maxNumber, nil, &part2Answer, &occuranceMap2)
	fmt.Println("Part 2 Answer", part2Answer)
}
