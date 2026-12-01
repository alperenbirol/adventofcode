// Package input reads the puzzle input. By default it reads input.txt from
// the working directory (the day's folder when using `go run .`); set File to
// read something else, e.g. input.File = "example.txt".
//
// Errors panic: for puzzle code a missing or malformed input is always fatal,
// so callers stay one-liners.
package input

import (
	"os"
	"strconv"
	"strings"
)

// File is the file the functions in this package read.
var File = "input.txt"

// Read returns the whole input with trailing newlines trimmed.
// CRLF line endings are normalized to LF.
func Read() string {
	b, err := os.ReadFile(File)
	if err != nil {
		panic(err)
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	return strings.TrimRight(s, "\n")
}

// Lines returns the input split into lines.
func Lines() []string {
	s := Read()
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// Ints parses every whitespace-separated field of the input as an int.
func Ints() []int {
	fields := strings.Fields(Read())
	out := make([]int, len(fields))
	for i, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			panic(err)
		}
		out[i] = n
	}
	return out
}
