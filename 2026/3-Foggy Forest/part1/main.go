package main

import (
	"aoc/common/input"
	"fmt"
)

// finding squares in a grid.
// they are aligned so no tilted squares at least.
// ill do this by checking every possibility, except for when top left isnt in fact a tree

type position rune
type grid [][]position

const (
	tree   = position('#')
	ground = position('.')
)

func main() {
	grid := toPositionGrid(input.Lines())

	amount := grid.traverse()

	fmt.Println(amount)
}

func toPositionGrid(lines []string) grid {
	grid := make(grid, len(lines))

	for line, row := range lines {
		grid[line] = make([]position, len(row))
		for idx, char := range row {
			switch position(char) {
			case tree:
				grid[line][idx] = tree
			case ground:
				grid[line][idx] = ground
			default:
				panic("should not have happened")
			}
		}
	}

	return grid
}

func (grid grid) traverse() int {
	amountOfSquares := 0
	for line, row := range grid {
		for idx, position := range row {
			if position == ground {
				continue
			}

			// square size
			for size := 1; size < min(len(row)-idx, len(grid)-line); size++ {
				if grid.isSquare(line, idx, size) {
					amountOfSquares++
				}
			}
		}
	}

	return amountOfSquares
}

func (grid grid) isSquare(line, idx, size int) bool {
	return grid[line][idx] == tree &&
		grid[line][idx+size] == tree &&
		grid[line+size][idx] == tree &&
		grid[line+size][idx+size] == tree
}
