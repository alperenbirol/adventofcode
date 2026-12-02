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
	program := input.Read()

	pos := 0

	for _, char := range program {
		distance := getDistance(rune(pattern[pos%len(pattern)]), char)
		pos += distance
	}

	fmt.Println(pos)
}

func getDistance(currentWaypoint rune, targetWaypoint rune) int {
	if currentWaypoint == targetWaypoint {
		return len(pattern)
	}

	currentWaypointPos := waypointMap[currentWaypoint]
	targetWaypointPos := waypointMap[targetWaypoint]

	return (targetWaypointPos - currentWaypointPos + 6) % 6
}
