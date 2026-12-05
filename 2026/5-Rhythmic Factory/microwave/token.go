package microwave

import (
	"fmt"
	"strconv"
)

type tokenKind byte

const (
	tokenOpenBracket tokenKind = iota
	tokenCloseBracket
	tokenNumber
	tokenStar
	tokenSlash
	tokenArrow
	tokenWord
	tokenEnd
)

// DEBUG: for debug only
// !! remove before commit
var tokenKindNames = []string{"[", "]", "number", "*", "/", "->", "word", "end"}

func (tok token) String() string {
	return fmt.Sprintf("%s %q", tokenKindNames[tok.kind], tok.text)
}

type token struct {
	kind tokenKind
	text string
}

func (tok token) number() int {
	if tok.kind != tokenNumber {
		panic(fmt.Sprintf("expected a number, got %v", tok))
	}

	value, err := strconv.Atoi(tok.text)
	if err != nil {
		panic(fmt.Sprintf("number out of range: %v", tok))
	}

	return value
}

func kindOf(char byte) tokenKind {
	switch {
	case isDigit(char):
		return tokenNumber
	case isLetter(char):
		return tokenWord
	}

	switch char {
	case '[':
		return tokenOpenBracket
	case ']':
		return tokenCloseBracket
	case '*':
		return tokenStar
	case '/':
		return tokenSlash
	case '-':
		return tokenArrow
	}

	panic(fmt.Sprintf("invalid character: %q", char))
}

func isDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

func isLetter(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}

func isWhitespace(char byte) bool {
	return char == ' ' || char == '\t' || char == '\n'
}
