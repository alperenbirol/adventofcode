package main

import (
	"aoc/common/input"
	"fmt"

	"aoc/2026/day5/microwave"
)

func main() {
	buttons := microwave.Parse(input.Read())

	outputs := map[int]struct{}{
		0: {}, // no buttons pressed, 0 is an actual output
	}
	currentOutputs := []int{0} // no buttons pressed, 0 is an actual output

	for len(currentOutputs) > 0 {
		var next []int

		for _, value := range currentOutputs {
			for _, b := range buttons {
				result := b.Press(value)
				if result > 9999 {
					result = value
				}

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
