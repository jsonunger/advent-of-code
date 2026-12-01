package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/jsonunger/advent-of-code/utils"
)

func multiplyIDs(lines []string, sorter func(a, b int, idMap map[int]int) int) int {
	idMap := make(map[int]int)
	for _, line := range lines {
		id := utils.ConvertStringToInt(line)
		idMap[id]++
	}

	ids := slices.Collect(maps.Keys(idMap))

	slices.SortFunc(ids, func(a, b int) int {
		return sorter(a, b, idMap)
	})

	commonIDs := ids[:3]
	product := 1

	for _, id := range commonIDs {
		product *= id
	}

	return product
}

func part1(lines []string) interface{} {
	return multiplyIDs(lines, func(a, b int, idMap map[int]int) int {
		return cmp.Compare(idMap[b], idMap[a])
	})
}

func part2(lines []string) interface{} {
	return multiplyIDs(lines, func(a, b int, idMap map[int]int) int {
		return cmp.Compare(idMap[a], idMap[b])
	})
}

func main() {
	testCase := utils.ReadLines("./2026/day1/test_case.txt")
	input := utils.ReadLines("./2026/day1/input.txt")

	// PART 1
	fmt.Printf("PART 1 EXAMPLE: %v\n", part1(testCase))
	fmt.Printf("PART 1 RESULT: %v\n", part1(input))

	// // PART 2
	fmt.Printf("PART 2 EXAMPLE: %v\n", part2(testCase))
	fmt.Printf("PART 2 RESULT: %v\n", part2(input))
}
