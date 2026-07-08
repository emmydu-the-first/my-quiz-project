package asciiart

import (
	"fmt"
	"strings"
)

func ValidateInput(text string) (rune, error) {
	for _, ch := range text {
		if ch < 32 || ch > 126 {
			return ch, fmt.Errorf("unsuppported character %c", ch)
		}
	}
	return 0, nil
}

func SplitInput(text string) []string {
	return strings.Split(text, "\n")
}
