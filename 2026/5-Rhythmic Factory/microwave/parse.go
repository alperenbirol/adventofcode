package microwave

import "fmt"

func Parse(source string) Buttons {
	lex := lexer{source: source}

	buttons := Buttons{}

	var label []token
	for tok := lex.next(); tok.kind != tokenEnd; tok = lex.next() {
		switch tok.kind {
		case tokenOpenBracket:
			label = nil // trying to parse starting from [
		case tokenCloseBracket:
			buttons = append(buttons, buttonFromLabel(label)) // and ending with ] here
		default:
			label = append(label, tok)
		}
	}

	return buttons
}

func buttonFromLabel(label []token) button {
	switch {
	case matches(label, tokenNumber):
		return newButton(kindAppend, label[0].number())

	case matches(label, tokenStar, tokenNumber):
		return newButton(kindMultiply, label[1].number())

	case matches(label, tokenSlash, tokenNumber):
		divisor := label[1].number()
		if divisor == 0 {
			panic("button divides by zero")
		}
		return newButton(kindDivide, divisor)

	case matches(label, tokenNumber, tokenArrow, tokenNumber):
		from, to := label[0].number(), label[2].number()
		if from > 9 || to > 9 {
			panic(fmt.Sprintf("replace only works on single digits: %v", label))
		}
		return newButton(kindReplace, from, to)

	case matches(label, tokenWord):
		switch label[0].text {
		case "oct":
			return newButton(kindOctal)
		case "bksp":
			return newButton(kindBackspace)
		}
	}

	panic(fmt.Sprintf("unknown button: %v", label))
}

func matches(label []token, kinds ...tokenKind) bool {
	if len(label) != len(kinds) {
		return false
	}

	for i, kind := range kinds {
		if label[i].kind != kind {
			return false
		}
	}

	return true
}
