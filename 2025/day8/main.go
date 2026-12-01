package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/jsonunger/advent-of-code/utils"
)

type JunctionBox struct {
	id        int
	x         int
	y         int
	z         int
	Circuit   int
	distances map[int]float64
}

func (j *JunctionBox) GetDistance(other *JunctionBox) float64 {
	if distance, ok := j.distances[other.id]; ok {
		return distance
	}
	dx := float64(j.x - other.x)
	dy := float64(j.y - other.y)
	dz := float64(j.z - other.z)
	distance := math.Sqrt(dx*dx + dy*dy + dz*dz)
	j.distances[other.id] = distance
	return distance
}

type Circuit struct {
	connections []*JunctionBox
}

func part1(lines []string, numConnections int) interface{} {
	junctionBoxes := []JunctionBox{}
	for i, line := range lines {
		parts := strings.Split(line, ",")
		jb := JunctionBox{
			id:        i,
			x:         utils.ConvertStringToInt(parts[0]),
			y:         utils.ConvertStringToInt(parts[1]),
			z:         utils.ConvertStringToInt(parts[2]),
			distances: map[int]float64{},
			Circuit:   i,
		}
		junctionBoxes = append(junctionBoxes, jb)
	}

	// connections := [][]int{}
	existingConnections := map[int]map[int]bool{}

	for numConnections > 0 {
		fmt.Println("CHECKING NEXT CONNECTION", numConnections)
		numConnections--

		minDistance := math.MaxFloat64
		boxes := []JunctionBox{}

		for _, junctionBox := range junctionBoxes {
			for _, other := range junctionBoxes {
				if junctionBox.id == other.id {
					continue
				}
				if conn, ok := existingConnections[junctionBox.id]; ok {
					if _, ok := conn[other.id]; ok {
						fmt.Println("CONNECTION ALREADY EXISTS", junctionBox.id, other.id)
						continue
					}
				}
				distance := junctionBox.GetDistance(&other)
				if distance < minDistance {
					minDistance = distance
					boxes = []JunctionBox{junctionBox, other}
				}
			}
		}

		fmt.Println("MIN DISTANCE", minDistance, boxes)

		boxes[0].Circuit = boxes[1].Circuit
		if _, ok := existingConnections[boxes[0].id]; !ok {
			existingConnections[boxes[0].id] = map[int]bool{}
		}
		existingConnections[boxes[0].id][boxes[1].id] = true
	}

	return existingConnections
}

func part2(lines []string) interface{} {
	return nil
}

func main() {
	testCase := utils.ReadLines("./2025/day8/test_case.txt")
	// input := utils.ReadLines("./2025/day8/input.txt")

	// PART 1
	fmt.Printf("PART 1 EXAMPLE: %v\n", part1(testCase, 10))
	// fmt.Printf("PART 1 RESULT: %v\n", part1(input, 1000))

	// // PART 2
	// fmt.Printf("PART 2 EXAMPLE: %v\n", part2(testCase))
	// fmt.Printf("PART 2 RESULT: %v\n", part2(input))
}
