package main

import (
	"aoc/common/input"
	"fmt"

	"aoc/2026/day5/microwave"
)

func main() {
	buttons := microwave.Parse(input.Read())

	maxSize := 3
	outputs := map[int]struct{}{
		0: {}, // no buttons pressed, 0 is an actual output
	}
	currentOutputs := []int{0} // no buttons pressed, 0 is an actual output

	for presses := 1; presses <= maxSize; presses++ {
		var next []int

		for _, value := range currentOutputs {
			for _, b := range buttons {
				result := b.Press(value)

				if _, ok := outputs[result]; !ok {
					outputs[result] = struct{}{}
					next = append(next, result)
				}
			}
		}

		currentOutputs = next
	}

	sum := 0
	for value := range outputs {
		sum += value
	}
	fmt.Println(sum)
}
