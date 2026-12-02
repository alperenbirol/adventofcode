package main

import (
	"aoc/common/input"
	"fmt"
)

const pattern = "roygbv"

// Essentially doing this:
// r = 0
// o = 1
// y = 2
// g = 3
// b = 4
// v = 5
// just wanted to make the roygbv pattern explicit, it is repetitive, but i'd prefer this so that it is obvious
var waypointMap = map[rune]int{
	rune(pattern[0]): 0,
	rune(pattern[1]): 1,
	rune(pattern[2]): 2,
	rune(pattern[3]): 3,
	rune(pattern[4]): 4,
	rune(pattern[5]): 5,
}

func main() {
	instructionSet := countInstructions(input.Read())

	program := createProgram(instructionSet)

	distance := executeProgram(program)

	fmt.Println(distance)
}

func createProgram(instructionSet map[rune]int) string {
	program := ""

	currentWaypoint := rune(pattern[0])
	for len(instructionSet) > 0 {
		furthestWaypoint := getFurthestWaypoint(currentWaypoint, instructionSet)

		program += string(furthestWaypoint)
		instructionSet[furthestWaypoint]--
		currentWaypoint = furthestWaypoint
		if instructionSet[currentWaypoint] == 0 {
			delete(instructionSet, currentWaypoint)
		}
	}

	return program
}

func getFurthestWaypoint(currentWaypoint rune, instructionSet map[rune]int) rune {
	idx := waypointMap[currentWaypoint]

	for i := 0; i < len(pattern); i++ {
		waypoint := rune(pattern[(idx-i+6)%6])
		if instructionSet[waypoint] > 0 {
			return rune(waypoint)
		}
	}

	panic("no")
}

func countInstructions(program string) map[rune]int {
	instructions := make(map[rune]int)
	for _, char := range program {
		instructions[char]++
	}

	return instructions
}

func getDistance(currentWaypoint rune, targetWaypoint rune) int {
	if currentWaypoint == targetWaypoint {
		return len(pattern)
	}

	currentWaypointPos := waypointMap[currentWaypoint]
	targetWaypointPos := waypointMap[targetWaypoint]

	return (targetWaypointPos - currentWaypointPos + 6) % 6
}

func executeProgram(program string) int {
	pos := 0

	for _, char := range program {
		distance := getDistance(rune(pattern[pos%len(pattern)]), char)
		pos += distance
	}

	return pos
}
