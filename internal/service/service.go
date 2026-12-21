package service

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert detects the input format and converts it to the other format.
func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("empty input")
	}

	isMorse := strings.IndexFunc(input, func(r rune) bool {
		return r != '.' && r != '-' && !unicode.IsSpace(r)
	}) == -1

	if isMorse {
		for _, symbol := range strings.Fields(input) {
			if morse.MorseToRune(symbol) == 0 {
				return "", fmt.Errorf("invalid Morse symbol %q", symbol)
			}
		}
		input = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(input)
		return morse.ToText(input), nil
	}

	result := morse.ToMorse(input)
	if result == "" {
		return "", errors.New("input contains no supported characters")
	}
	return result, nil
}
