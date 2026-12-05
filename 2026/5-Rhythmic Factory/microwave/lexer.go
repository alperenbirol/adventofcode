package microwave

import "fmt"

type lexer struct {
	source string
	pos    int
}

func (l *lexer) next() token {
	l.skipWhitespace()

	if l.pos >= len(l.source) {
		return token{kind: tokenEnd}
	}

	kind := kindOf(l.source[l.pos])
	switch kind {
	case tokenNumber:
		return l.takeWhile(kind, isDigit)
	case tokenWord:
		return l.takeWhile(kind, isLetter)
	case tokenArrow:
		if !l.startsWith("->") {
			panic(fmt.Sprintf("expected -> at position %d", l.pos))
		}
		return l.take(kind, len("->"))
	}

	return l.take(kind, 1)
}

func (l *lexer) skipWhitespace() {
	for l.pos < len(l.source) && isWhitespace(l.source[l.pos]) {
		l.pos++
	}
}

func (l *lexer) startsWith(text string) bool {
	return len(l.source)-l.pos >= len(text) && l.source[l.pos:l.pos+len(text)] == text
}

func (l *lexer) take(kind tokenKind, n int) token {
	text := l.source[l.pos : l.pos+n]
	l.pos += n
	return token{kind: kind, text: text}
}

func (l *lexer) takeWhile(kind tokenKind, belongs func(byte) bool) token {
	start := l.pos
	for l.pos < len(l.source) && belongs(l.source[l.pos]) {
		l.pos++
	}
	return token{kind: kind, text: l.source[start:l.pos]}
}
