package convert

import "aoc/common"

// package that does unsafe conversions
// just a convenience helper for aoc challenges.

func Abs[T common.Signed](num T) T {
	if num < 0 {
		return num * -1
	}

	return num
}
