package domain

import "testing"

type example struct {
	name, text string
	want       Result
}

const card = "0123456789012345"
const phone = "+70000000000"

var controls = []example{
	{"block", "Заблокируйте карту " + card, Result{card, "", "block"}},
	{"unblock", "РАЗБЛОКИРУЙТЕ карту " + card + ", тел. " + phone, Result{card, phone, "unblock"}},
	{"conflict", "Заблокируйте или разблокируйте карту " + card, Result{card, "", "unknown"}},
	{"no_command", "Позвоните " + phone, Result{"", phone, "unknown"}},
	{"no_details", "Заблокируйте карту", Result{"", "", "block"}},
}

func TestParser(t *testing.T) {
	cases := []example{
		{"phone_plain", "тел. 70000000000", Result{"", "70000000000", "unknown"}},
		{"phone_short", "7000000000", Result{"", "", "unknown"}},
		{"phone_long", "700000000000", Result{"", "", "unknown"}},
		{"card_short", "123456789012345", Result{"", "", "unknown"}},
		{"card_long", "12345678901234567", Result{"", "", "unknown"}},
		{"card_plus", "+" + card, Result{"", "", "unknown"}},
		{"first_of_each", phone + " " + card + " 1111111111111111 71111111111", Result{card, phone, "unknown"}},
		{"negated_block", "Не заблокируйте карту", Result{"", "", "unknown"}},
		{"negated_unblock", "НЕ РАЗБЛОКИРУЙТЕ", Result{"", "", "unknown"}},
		{"uppercase", "ЗАБЛОКИРУЙТЕ", Result{"", "", "block"}},
		{"mixed_case", "Разблокируйте", Result{"", "", "unblock"}},
		{"balance", "Баланс", Result{"", "", "unknown"}},
		{"both", "Заблокируйте или разблокируйте", Result{"", "", "unknown"}},
		{"punctuation", "Разблокировать! Карта: " + card + ".", Result{card, "", "unblock"}},
		{"legacy_block", "ЗАБЛОКИРУЙТЕ 1234567890123456", Result{"1234567890123456", "", "block"}},
		{"legacy_phone", "Разблокируйте +79990000000", Result{"", "+79990000000", "unblock"}},
		{"legacy_conflict", "заблокировать или разблокировать?", Result{"", "", "unknown"}},
	}
	for _, tc := range append(cases, controls...) {
		t.Run(tc.name, func(t *testing.T) {
			if got := (Parser{}).Parse(tc.text); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

// Повторяемость на пяти контрольных сообщениях (Q5).
func TestRepeatability(t *testing.T) {
	first := make([]Result, len(controls))
	for pass := 0; pass < 2; pass++ {
		for i, tc := range controls {
			got := (Parser{}).Parse(tc.text)
			if got != tc.want || (pass == 1 && got != first[i]) {
				t.Fatalf("pass %d, %s: %+v", pass+1, tc.name, got)
			}
			first[i] = got
			t.Logf("pass=%d case=%s fields_match=true", pass+1, tc.name)
		}
	}
}
