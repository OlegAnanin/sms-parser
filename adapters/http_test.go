package adapters

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sms/application"
	"sms/domain"
)

func TestHTTP(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	defer func() {
		if !closed {
			if err := f.Close(); err != nil {
				t.Error(err)
			}
		}
	}()
	m := new(Metrics)
	service := application.Service{Parser: domain.Parser{}, Audit: Audit{log.New(f, "", 0)}, Metrics: m, MaxText: 2048}
	h := httptest.NewServer(Routes(service, m, 32768))
	defer h.Close()
	post := func(body string, status int) string {
		t.Helper()
		resp, err := http.Post(h.URL+"/parse", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(resp.Body)
		if closeErr := resp.Body.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err != nil || resp.StatusCode != status || !json.Valid(b) {
			t.Fatalf("%d %s %v", resp.StatusCode, b, err)
		}
		return string(b)
	}
	for _, bad := range []string{`{}`, `{"text":" "}`, `{"text":"a"}{}`, `{"text":1}`, fmt.Sprintf(`{"text":"%s"}`, strings.Repeat("я", 2049)), `{"TEXT":"x"}`, `{"text":"a","text":"b"}`, `{"text":"x","other":1}`, `{"text":null}`, "{\"text\":\"\xff\"}"} {
		if post(bad, 400) != "{\"error\":\"invalid request\"}\n" {
			t.Fatal("unexpected input error")
		}
	}
	for i := 0; i < 2; i++ {
		var got domain.Result
		err := json.Unmarshal([]byte(post(`{"text":"Заблокировать 1234567890123456"}`, 200)), &got)
		if err != nil || got != (domain.Result{Card: "1234567890123456", Type: "block"}) {
			t.Fatal(got, err)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "operation=block\noperation=block\n" {
		t.Fatal(string(b), err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	closed = true
	if post(`{"text":"проверка"}`, 500) != "{\"error\":\"audit unavailable\"}\n" {
		t.Fatal("unexpected audit error")
	}
	if m.Total.Load() != 2 {
		t.Fatal(m.Total.Load())
	}
}
