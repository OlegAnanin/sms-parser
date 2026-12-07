package domain

import (
    "regexp"
    "strings"
)

type Result struct {
    Card string `json:"card"`
    Phone string `json:"phone"`
    Type string `json:"type"`
}

type Parser struct{}
var numbers = regexp.MustCompile(`[+]?[0-9]+`)

func (Parser) Parse(text string) Result {
    r := Result{Type:"unknown"}
    for _, n := range numbers.FindAllString(text,-1) {
        digits := strings.TrimPrefix(n, "+")
        switch {
        case len(n)==16 && len(digits)==16 && r.Card=="":
            r.Card=n
        case len(digits)==11 && r.Phone=="":
            r.Phone=n
        }
    }
    lower := strings.ToLower(text)
    block := strings.Contains(lower,"заблоки")
    unblock := strings.Contains(lower,"разблоки")
    switch {
    case block && !unblock: r.Type="block"
    case unblock && !block: r.Type="unblock"
    }
    return r
}
