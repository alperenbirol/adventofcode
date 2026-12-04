package main

import (
	"aoc/common/input"
	"fmt"
)

type colour byte
type instruction colour

type barcode []colour
type instructions []instruction

const (
	red     colour = 'r'
	orange  colour = 'o'
	yellow  colour = 'y'
	green   colour = 'g'
	blue    colour = 'b'
	violet  colour = 'v'
	unknown colour = '?'
)

func main() {
	barcodes := parseBarcodes(input.Lines())

	amountOfInstructions := 0
	for _, currentBarcode := range barcodes {
		amountOfInstructions += len(currentBarcode.shortestInstructions())
	}

	fmt.Println(amountOfInstructions)
}

func parseBarcodes(lines []string) []barcode {
	barcodes := make([]barcode, len(lines))

	for lineIdx, line := range lines {
		barcodes[lineIdx] = barcode(line)
	}

	return barcodes
}

func (b barcode) shortestInstructions() instructions {
	candidate := instructions{}

	for length := 1; length <= len(b); length++ {
		candidate = b.buildCandidate(length)
		if b.instructionIsValid(candidate) {
			return candidate
		}
	}

	panic("could not find a valid instruction")
}

func (b barcode) instructionIsValid(candidate instructions) bool {
	for position, expected := range b {
		if !expected.matches(candidate[position%len(candidate)]) {
			return false
		}
	}

	return true
}

func (expected colour) matches(printed instruction) bool {
	return expected == unknown || expected == colour(printed)
}

func (b barcode) buildCandidate(length int) instructions {
	candidate := make(instructions, length)

	for slot := 0; slot < length; slot++ {
		candidate[slot] = instruction(unknown)
		for position := slot; position < len(b); position += length {
			if b[position] != unknown {
				candidate[slot] = instruction(b[position])
				break
			}
		}
	}

	return candidate
}
