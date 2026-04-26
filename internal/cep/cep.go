package cep

import (
	"fmt"
	"strings"
	"unicode"
)

func Normalize(input string) (string, error) {
	var builder strings.Builder
	builder.Grow(len(input))

	for _, r := range input {
		if unicode.IsDigit(r) {
			builder.WriteRune(r)
		}
	}

	normalized := builder.String()
	if len(normalized) != 8 {
		return "", fmt.Errorf("CEP deve conter 8 digitos, recebido %q", input)
	}

	return normalized, nil
}
