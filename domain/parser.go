package domain

import (
	"regexp"
	"strings"
)

type Result struct {
	Card  string `json:"card"`
	Phone string `json:"phone"`
	Type  string `json:"type"`
}

type Parser struct{}

// Длина реквизитов по контракту API.
const (
	cardDigits  = 16
	phoneDigits = 11
)

var (
	numbers = regexp.MustCompile(`[+]?[0-9]+`)
	words   = regexp.MustCompile(`[\p{L}]+`)
)

func (Parser) Parse(text string) Result {
	r := Result{Type: operation(text)}
	for _, n := range numbers.FindAllString(text, -1) {
		digits := strings.TrimPrefix(n, "+")
		switch {
		case len(n) == cardDigits && len(digits) == cardDigits && r.Card == "":
			r.Card = n
		case len(digits) == phoneDigits && r.Phone == "":
			r.Phone = n
		}
	}
	return r
}

// Отрицание учитывается только непосредственно перед командой.
func operation(text string) string {
	block, unblock := false, false
	previous := ""
	for _, word := range words.FindAllString(strings.ToLower(text), -1) {
		b := strings.HasPrefix(word, "заблоки")
		u := strings.HasPrefix(word, "разблоки")
		if previous == "не" && (b || u) {
			return "unknown"
		}
		block = block || b
		unblock = unblock || u
		previous = word
	}
	switch {
	case block && !unblock:
		return "block"
	case unblock && !block:
		return "unblock"
	default:
		return "unknown"
	}
}
