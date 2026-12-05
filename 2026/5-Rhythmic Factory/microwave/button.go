package microwave

type buttonKind byte

const (
	kindAppend buttonKind = iota
	kindMultiply
	kindDivide
	kindReplace
	kindOctal
	kindBackspace
)

type button struct {
	kind     buttonKind
	operands []int
}

type Buttons []button

func newButton(kind buttonKind, operands ...int) button {
	return button{kind, operands}
}

func (buttons Buttons) PressAll(display int) int {
	for _, b := range buttons {
		display = b.Press(display)
	}

	return display
}

func (b button) Press(display int) int {
	switch b.kind {
	case kindAppend:
		return appendNumber(display, b.operands[0])
	case kindMultiply:
		return display * b.operands[0]
	case kindDivide:
		return display / b.operands[0]
	case kindReplace:
		return replaceDigit(display, b.operands[0], b.operands[1])
	case kindOctal:
		return octalDigits(display)
	case kindBackspace:
		return display / 10
	}

	panic("unknown button kind")
}

func appendNumber(display, suffix int) int {
	shift := 10
	for shift <= suffix {
		shift *= 10
	}

	return display*shift + suffix
}

func replaceDigit(display, from, to int) int {
	result := 0
	place := 1

	for {
		digit := display % 10
		if digit == from {
			digit = to
		}

		result += digit * place
		place *= 10
		display /= 10

		if display == 0 {
			return result
		}
	}
}

func octalDigits(display int) int {
	result := 0
	place := 1

	for display > 0 {
		result += (display % 8) * place
		place *= 10
		display /= 8
	}

	return result
}
