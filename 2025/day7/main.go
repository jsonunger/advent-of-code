package main

import (
	"fmt"

	"github.com/jsonunger/advent-of-code/utils"
)

func part1(lines []string) interface{} {
	numSplits := 0

	beamIndices := map[int]bool{}

	for i, line := range lines {
		for j, char := range line {
			if char == 'S' {
				beamIndices[j] = true
			}
			if char == '^' {
				fmt.Println("SPLITTING BEAM AT INDEX", j, "ON LINE", i)
				currentLeft, hasLeft := beamIndices[j-1]
				currentRight, hasRight := beamIndices[j+1]

				if !hasLeft || !currentLeft {
					beamIndices[j-1] = true
				}
				if !hasRight || !currentRight {
					beamIndices[j+1] = true
				}

				beamIndices[j] = false

				fmt.Println("CURRENT SPLITS", numSplits)
			}
		}
	}

	fmt.Println(beamIndices)

	return numSplits
}

func part2(lines []string) interface{} {
	return nil
}

func main() {
	testCase := utils.ReadLines("./2025/day7/test_case.txt")
	// input := utils.ReadLines("./2025/day7/input.txt")

	// PART 1
	fmt.Printf("PART 1 EXAMPLE: %v\n", part1(testCase))
	// fmt.Printf("PART 1 RESULT: %v\n", part1(input))

	// // PART 2
	// fmt.Printf("PART 2 EXAMPLE: %v\n", part2(testCase))
	// fmt.Printf("PART 2 RESULT: %v\n", part2(input))
}
