package main

import (
	"aoc/common/input"
	"fmt"
)

//  every container, is labeled with an of the things it contains
//  searching for three most common ids
//  gotta multiply them together at the end

type occurrence struct {
	id     int
	amount int
}

func main() {
	ids := input.Ints()

	occurrences := make(map[int]int)
	top3Occurrences := make(map[int]struct{})
	for _, id := range ids {
		occurrences[id]++
		handleOccurrenceRating(top3Occurrences, occurrences, id)
	}

	result := 1
	// 3 times
	for id := range top3Occurrences {
		result *= id
	}

	fmt.Println(result)
}

func handleOccurrenceRating(top map[int]struct{}, occurrences map[int]int, id int) {
	if len(top) < 3 {
		top[id] = struct{}{}
	}

	_, ok := top[id]
	if !ok {
		leastCommon := occurrence{id: 0, amount: 0}
		for topId := range top {
			if leastCommon.amount == 0 {
				leastCommon = occurrence{
					id:     topId,
					amount: occurrences[topId],
				}
				continue
			}

			if occurrences[topId] < leastCommon.amount {
				leastCommon = occurrence{
					id:     topId,
					amount: occurrences[topId],
				}
			}
		}
		if occurrences[id] > leastCommon.amount {
			delete(top, leastCommon.id)
			top[id] = struct{}{}
		}
	}

}
