package main

import (
	"aoc/common/input"
	"fmt"
)

// finding squares in a grid.
// there ARE ROTATED SQUARES THIS TIME!!!!!!!!!!!!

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

			for dRow := 0; dRow < len(grid); dRow++ {
				for dCol := 1; dCol < len(row); dCol++ {
					if grid.isSquare(line, idx, dRow, dCol) {
						amountOfSquares++
					}
				}
			}
		}
	}

	return amountOfSquares
}

func (grid grid) isTree(row, col int) bool {
	if row < 0 || col < 0 {
		return false
	}

	return (len(grid) > row) && (len(grid[row]) > col) && grid[row][col] == tree
}

func (grid grid) isSquare(line, idx, dRow, dCol int) bool {
	return grid.isTree(line, idx) &&
		grid.isTree(line+dRow, idx+dCol) && grid.isTree(line+dRow+dCol, idx+dCol-dRow) && grid.isTree(line+dCol, idx-dRow)
}
