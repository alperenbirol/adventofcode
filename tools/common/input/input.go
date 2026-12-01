// Package input reads the puzzle input. By default it reads input.txt from
// the working directory, or from its parent so it also works when running
// from inside a day's part1/ or part2/ folder. Set File to read something
// else, e.g. input.File = "example.txt".
//
// Errors panic: for puzzle code a missing or malformed input is always fatal,
// so callers stay one-liners.
package input

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// File is the file the functions in this package read.
var File = "input.txt"

// Read returns the whole input with trailing newlines trimmed.
// CRLF line endings are normalized to LF.
func Read() string {
	b, err := os.ReadFile(File)
	if errors.Is(err, fs.ErrNotExist) && !filepath.IsAbs(File) {
		b, err = os.ReadFile(filepath.Join("..", File))
	}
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
