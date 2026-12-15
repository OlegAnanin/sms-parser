package application

import (
	"errors"
	"strings"
	"testing"

	"sms/domain"
)

// Общий журнал вызовов трёх портов.
type spy struct {
	calls   []string
	input   string
	failure error
}

func (s *spy) Parse(text string) domain.Result {
	s.input = text
	s.calls = append(s.calls, "parse")
	return domain.Result{Type: "block", Card: "0123456789012345"}
}
func (s *spy) Record(kind string) error {
	s.calls = append(s.calls, "audit:"+kind)
	return s.failure
}
func (s *spy) Count() { s.calls = append(s.calls, "count") }

func TestService(t *testing.T) {
	disk := errors.New("write failed")
	for _, tc := range []struct {
		name, text    string
		fail, wantErr error
		order         string
	}{
		{"empty", "", nil, ErrInput, ""},
		{"spaces", " \t\n", nil, ErrInput, ""},
		{"unicode_space", "\u2003", nil, ErrInput, ""},
		{"above_limit", "яяч", nil, ErrInput, ""},
		{"at_limit", "ёж", nil, nil, "parse audit:block count"},
		{"single", "я", nil, nil, "parse audit:block count"},
		{"audit_error", "я", disk, disk, "parse audit:block"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ports := &spy{failure: tc.fail}
			svc := Service{Parser: ports, Audit: ports, Metrics: ports, MaxText: 2}
			got, err := svc.Run(tc.text)
			if !errors.Is(err, tc.wantErr) || strings.Join(ports.calls, " ") != tc.order {
				t.Fatalf("err=%v order=%v", err, ports.calls)
			}
			if tc.order != "" && ports.input != tc.text {
				t.Fatal("input changed")
			}
			want := domain.Result{}
			if tc.wantErr == nil {
				want = domain.Result{Type: "block", Card: "0123456789012345"}
			}
			if got != want {
				t.Fatalf("unexpected result: %+v", got)
			}
		})
	}
}
