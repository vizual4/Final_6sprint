package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ParseCode(code string) (string, error) {
	if len(code) == 0 || strings.HasPrefix(code, " ") {
		return "", fmt.Errorf("empty value")
	}

	if strings.HasPrefix(code, ".") || strings.HasPrefix(code, "-") {
		return morse.ToText(code), nil
	}

	return morse.ToMorse(code), nil
}
