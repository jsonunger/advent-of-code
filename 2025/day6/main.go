package main

import (
	"fmt"
	"strings"

	"github.com/jsonunger/advent-of-code/utils"
)

func calculateGroupTotal(group []int, operator string) int {
	total := group[0]

	for _, num := range group[1:] {
		if operator == "+" {
			total += num
		} else if operator == "*" {
			total *= num
		}
	}
	return total
}

func part1(lines []string) interface{} {
	total := 0
	groups := [][]int{}
	for i, line := range lines {
		parts := strings.Fields(line)

		for j, part := range parts {
			if i == len(lines)-1 {
				total += calculateGroupTotal(groups[j], part)
				continue
			}
			if len(groups) < j+1 {
				groups = append(groups, []int{})
			}
			groups[j] = append(groups[j], utils.ConvertStringToInt(part))
		}
	}
	return total
}

func calculateGroupTotalPart2(group []string, operator string) int {
	ints := []int{}
	found := true
	for {
		if !found {
			break
		}
		found = false
		newNumString := ""
		for i, numString := range group {
			if len(numString) == 0 {
				continue
			}
			found = true
			newNumString += string(numString[len(numString)-1])
			group[i] = group[i][:len(group[i])-1]
		}
		if found == false {
			break
		}

		ints = append(ints, utils.ConvertStringToInt(newNumString))
	}
	fmt.Println(ints)

	return 0
}

func part2(lines []string) interface{} {
	total := 0
	groups := [][]string{}
	for i, line := range lines {
		parts := strings.Fields(line)

		for j, part := range parts {
			if i == len(lines)-1 {
				total += calculateGroupTotalPart2(groups[j], part)
				continue
			}
			if len(groups) < j+1 {
				groups = append(groups, []string{})
			}
			groups[j] = append(groups[j], part)
		}
	}
	return total
}

func main() {
	testCase := utils.ReadLines("./2025/day6/test_case.txt")
	input := utils.ReadLines("./2025/day6/input.txt")

	// PART 1
	fmt.Printf("PART 1 EXAMPLE: %v\n", part1(testCase))
	fmt.Printf("PART 1 RESULT: %v\n", part1(input))

	// // PART 2
	fmt.Printf("PART 2 EXAMPLE: %v\n", part2(testCase))
	// fmt.Printf("PART 2 RESULT: %v\n", part2(input))
}
