package saga

import (
	"errors"
	"strconv"
	"strings"
)

// numbersIn reads the numbers of a line that a person may have edited: each of the
// words in before, and then a number. It stops at the first that is not there, and does
// not look at what follows the last. Spaces do not matter.
func numbersIn(text string, before ...string) []string {
	var found []string
	for _, words := range before {
		for _, word := range strings.Fields(words) {
			rest, is := strings.CutPrefix(strings.TrimLeft(text, " "), word)
			if !is {
				return found
			}
			text = rest
		}
		text = strings.TrimLeft(text, " ")
		// The longest beginning that is a number: 5 of "5s", 1.2 of "1.2.3". One that is
		// too large is not cut until it fits. No number here is as long as 64, and the
		// file comes with the project: a line of signs must not be tried at every length.
		end := min(64, len(text)-len(strings.TrimLeft(text, "+-.0123456789eEinfINF")))
		for end > 0 {
			if _, err := strconv.ParseFloat(text[:end], 64); err == nil || errors.Is(err, strconv.ErrRange) {
				break
			}
			end--
		}
		if end == 0 {
			return found
		}
		found, text = append(found, text[:end]), text[end:]
	}
	return found
}

// setInts and setFloats leave alone what has no number of its kind.
func setInts(found []string, to ...*int) {
	for i, number := range found {
		if n, err := strconv.Atoi(number); err == nil {
			*to[i] = n
		}
	}
}

func setFloats(found []string, to ...*float64) {
	for i, number := range found {
		if n, err := strconv.ParseFloat(number, 64); err == nil {
			*to[i] = n
		}
	}
}
