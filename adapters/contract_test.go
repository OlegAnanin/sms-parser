package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sms/application"
	"sms/domain"
)

const marker = "CONTROL-X97"
const cardNumber = "0123456789012345"
const phoneNumber = "+70000000000"
const sample = `{"text":"CONTROL-X97 Разблокируйте карту 0123456789012345, тел. +70000000000"}`

func endpoint(out io.Writer) http.Handler {
	m := new(Metrics)
	svc := application.Service{MaxText: 2048, Parser: domain.Parser{}, Audit: Audit{Logger: log.New(out, "", log.LstdFlags|log.LUTC)}, Metrics: m}
	return Routes(svc, m, 32768)
}

func exchange(h http.Handler, method, path, body, media string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", media)
	h.ServeHTTP(w, r)
	return w
}

func parse(h http.Handler, body string) *httptest.ResponseRecorder {
	return exchange(h, "POST", "/parse", body, "application/json; charset=utf-8")
}

func metric(t *testing.T, h http.Handler, want int) string {
	t.Helper()
	w := exchange(h, "GET", "/metrics", "", "")
	if w.Code != 200 || w.Body.String() != fmt.Sprintf("sms_processed_total %d\n", want) || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("metric %d %q", w.Code, w.Body)
	}
	return w.Body.String()
}

func TestContract(t *testing.T) {
	const small = `{"text":"x"}`
	padded := small + strings.Repeat(" ", 32768-len(small))
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"missing", "{}", 400}, {"empty", `{"text":""}`, 400}, {"spaces", `{"text":"   "}`, 400},
		{"no_closing_brace", `{"text":"a"`, 400}, {"broken", `{"text":`, 400}, {"null", `{"text":null}`, 400}, {"numeric", `{"text":42}`, 400},
		{"array", `[]`, 400}, {"wrong_case", `{"TEXT":"x"}`, 400},
		{"duplicate", `{"text":"one","text":"two"}`, 400},
		{"extra", `{"text":"x","test":0}`, 400}, {"two_objects", small + small, 400},
		{"invalid_utf8", "{\"text\":\"\xff\"}", 400},
		{"too_many_chars", `{"text":"` + strings.Repeat("я", 2049) + `"}`, 400},
		{"exact_bytes", padded, 200}, {"above_bytes", padded + " ", 400},
		{"single_char", small, 200}, {"trailing_space", small + " ", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var audit bytes.Buffer
			h := endpoint(&audit)
			w := parse(h, tc.body)
			if w.Code != tc.status || w.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("code %d or content type", w.Code)
			}
			if tc.status == 400 {
				if w.Body.String() != "{\"error\":\"invalid request\"}\n" || audit.Len() != 0 {
					t.Fatal("invalid error contract or audit")
				}
				metric(t, h, 0)
			} else {
				if w.Body.String() != "{\"card\":\"\",\"phone\":\"\",\"type\":\"unknown\"}\n" {
					t.Fatal(w.Body)
				}
				metric(t, h, 1)
			}
		})
	}
}

func TestRoutes(t *testing.T) {
	h := endpoint(io.Discard)
	for _, tc := range []struct {
		method, path, media string
		status              int
	}{
		{"GET", "/parse", "", 405}, {"POST", "/metrics", "application/json", 405},
		{"POST", "/missing", "application/json", 404}, {"POST", "/parse", "text/plain", 400},
		{"POST", "/parse", "", 400},
	} {
		t.Run(tc.method+tc.path+"-"+tc.media, func(t *testing.T) {
			if w := exchange(h, tc.method, tc.path, sample, tc.media); w.Code != tc.status {
				t.Fatal(w.Code)
			}
		})
	}
	metric(t, h, 0)
}

func TestRecovery(t *testing.T) {
	var audit bytes.Buffer
	h := endpoint(&audit)
	for i, n := range []int{0, 2049, 2048} {
		w := parse(h, `{"text":"`+strings.Repeat("ю", n)+`"}`)
		if w.Code != []int{400, 400, 200}[i] {
			t.Fatal(n, w.Code)
		}
		t.Logf("chars=%d http=%d", n, w.Code)
	}
	metric(t, h, 1)
	if strings.Count(audit.String(), "\n") != 1 {
		t.Fatal("unexpected audit count")
	}
}

func TestHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit")
	if err := os.WriteFile(path, []byte("prior\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			t.Error(err)
		}
	})
	h := endpoint(f)
	before := metric(t, h, 0)
	w := parse(h, `{"text":"Заблокируйте карту 1234567890123456"}`)
	if w.Code != 200 || w.Body.String() != "{\"card\":\"1234567890123456\",\"phone\":\"\",\"type\":\"block\"}\n" {
		t.Fatal(w.Body)
	}
	if w := parse(h, sample); w.Code != 200 || w.Body.String() != "{\"card\":\"0123456789012345\",\"phone\":\"+70000000000\",\"type\":\"unblock\"}\n" {
		t.Fatal(w.Body)
	}
	if parse(h, `{"text":""}`).Code != 400 {
		t.Fatal("expected rejection")
	}
	after := metric(t, h, 2)
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	orig, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(orig), "\n")
	if len(lines) != 4 || lines[0] != "prior" || lines[3] != "" {
		t.Fatal("invalid history")
	}
	for i, op := range []string{"block", "unblock"} {
		stamp, ok := strings.CutSuffix(lines[i+1], " operation="+op)
		if !ok {
			t.Fatal("wrong order")
		}
		if _, err := time.Parse("2006/01/02 15:04:05", stamp); err != nil {
			t.Fatal(err)
		}
	}
	failed := parse(h, sample)
	if failed.Code != 500 || failed.Body.String() != "{\"error\":\"audit unavailable\"}\n" {
		t.Fatal("expected 500")
	}
	metric(t, h, 2)
	end, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(orig, end) {
		t.Fatal("history changed on failure")
	}
	t.Logf("before=%q after=%q audit=%q failure=%d", before, after, orig, failed.Code)
}

type unavailable struct{}

func (unavailable) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestPrivacy(t *testing.T) {
	var audit, diagnostics bytes.Buffer
	// Тест меняет общие потоки вывода процесса и выполняется последовательно.
	console, err := os.CreateTemp(t.TempDir(), "console")
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = console, console
	defer func() {
		os.Stdout, os.Stderr = stdout, stderr
		if err := console.Close(); err != nil {
			t.Error(err)
		}
	}()
	old := log.Writer()
	log.SetOutput(&diagnostics)
	defer log.SetOutput(old)
	h := endpoint(&audit)
	good := parse(h, sample)
	bad := parse(h, sample+"{}")
	failed := parse(endpoint(unavailable{}), sample)
	if good.Code != 200 || bad.Code != 400 || failed.Code != 500 {
		t.Fatal("missing branch")
	}
	output, err := os.ReadFile(console.Name())
	if err != nil {
		t.Fatal(err)
	}
	for channel, text := range map[string]string{"console": string(output), "audit": audit.String(), "logger": diagnostics.String(), "metrics": metric(t, h, 1), "error400": bad.Body.String(), "error500": failed.Body.String()} {
		for _, tag := range []string{marker, cardNumber, phoneNumber} {
			if strings.Contains(text, tag) {
				t.Errorf("sensitive marker in %s", channel)
			}
		}
		t.Logf("%s checked", channel)
	}
}

func TestConcurrentHTTP(t *testing.T) {
	var audit bytes.Buffer
	h := endpoint(&audit)
	srv := httptest.NewServer(h)
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 10 * time.Second
	const total = 110
	results := make(chan int, total)
	start := make(chan struct{})
	for i := 0; i < total; i++ {
		go func(i int) {
			<-start
			body := sample
			want := 200
			if i%11 == 0 {
				body = `{"text":""}`
				want = 400
			}
			r, err := client.Post(srv.URL+"/parse", "application/json", strings.NewReader(body))
			if err != nil {
				results <- 0
				return
			}
			data, err := io.ReadAll(r.Body)
			if closeErr := r.Body.Close(); err != nil || closeErr != nil || r.StatusCode != want || !json.Valid(data) {
				results <- 0
				return
			}
			if want == 200 {
				var got domain.Result
				if json.Unmarshal(data, &got) != nil || got != (domain.Result{Card: cardNumber, Phone: phoneNumber, Type: "unblock"}) {
					results <- 0
					return
				}
			}
			results <- want
		}(i)
	}
	close(start)
	counts := map[int]int{}
	for i := 0; i < total; i++ {
		counts[<-results]++
	}
	srv.Close()
	if counts[200] != 100 || counts[400] != 10 {
		t.Fatal(counts)
	}
	metric(t, h, 100)
	lines := strings.Split(strings.TrimSuffix(audit.String(), "\n"), "\n")
	if len(lines) != 100 {
		t.Fatal(len(lines))
	}
	for _, line := range lines {
		if !strings.HasSuffix(line, " operation=unblock") {
			t.Fatal("damaged record")
		}
	}
	t.Logf("http=%v delta=100 records=%d", counts, len(lines))
}

type failedResponse struct{ *httptest.ResponseRecorder }

func (f failedResponse) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriteFailure(t *testing.T) {
	var diagnostics bytes.Buffer
	old := log.Writer()
	log.SetOutput(&diagnostics)
	defer log.SetOutput(old)
	h := endpoint(io.Discard)
	for _, tc := range []struct{ method, path, message string }{
		{"POST", "/parse", "JSON response write failed"},
		{"GET", "/metrics", "metrics response write failed"},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(sample))
		r.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(failedResponse{httptest.NewRecorder()}, r)
		if !strings.Contains(diagnostics.String(), tc.message) {
			t.Fatal("missing diagnostic")
		}
	}
	for _, v := range []string{marker, cardNumber, phoneNumber} {
		if strings.Contains(diagnostics.String(), v) {
			t.Fatal("marker leaked")
		}
	}
	metric(t, h, 1)
}
