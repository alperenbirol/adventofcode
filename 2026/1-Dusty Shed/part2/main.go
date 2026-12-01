package main

import (
	"aoc/common/input"
	"fmt"
)

//  every container, is labeled with an of the things it contains
//  searching for three least common ids
//  gotta multiply them together at the end

func main() {
	ids := input.Ints()

	occurrences := make(map[int]int)
	for _, id := range ids {
		occurrences[id]++
	}

	leastOccurred := make(map[int]struct{})

	for id := range occurrences {
		if len(leastOccurred) < 3 {
			leastOccurred[id] = struct{}{}
			continue
		}

		mostCommon := 0
		for topId := range leastOccurred {
			if mostCommon == 0 {
				mostCommon = topId
				continue
			}

			if occurrences[topId] > occurrences[mostCommon] {
				mostCommon = topId
			}
		}

		if occurrences[id] < occurrences[mostCommon] {
			delete(leastOccurred, mostCommon)
			leastOccurred[id] = struct{}{}
		}
	}

	result := 1
	// 3 times
	for id := range leastOccurred {
		result *= id
	}

	fmt.Println(result)
}
