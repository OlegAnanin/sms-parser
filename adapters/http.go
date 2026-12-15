package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"unicode/utf8"

	"sms/application"
)

func Routes(s application.Service, m *Metrics, maxBody int64) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /parse", Handler(s, maxBody))
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if _, err := fmt.Fprintf(w, "sms_processed_total %d\n", m.Total.Load()); err != nil {
			log.Print("metrics response write failed")
		}
	})
	return mux
}

// При декодировании в структуру Go игнорирует регистр ключей
// и допускает повторную запись значения одного поля.
func readText(w http.ResponseWriter, r *http.Request, maxBody int64) (string, error) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return "", application.ErrInput
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil || !utf8.Valid(body) {
		return "", application.ErrInput
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return "", application.ErrInput
	}
	if key, err := dec.Token(); err != nil || key != "text" {
		return "", application.ErrInput
	}
	var text string
	if err := dec.Decode(&text); err != nil || dec.More() {
		return "", application.ErrInput
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return "", application.ErrInput
	}
	if dec.Decode(new(any)) != io.EOF {
		return "", application.ErrInput
	}
	return text, nil
}

func Handler(s application.Service, maxBody int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		text, err := readText(w, r, maxBody)
		if err != nil {
			invalid(w)
			return
		}
		result, err := s.Run(text)
		switch {
		case errors.Is(err, application.ErrInput):
			invalid(w)
		case err != nil:
			respond(w, http.StatusInternalServerError, map[string]string{"error": "audit unavailable"})
		default:
			respond(w, http.StatusOK, result)
		}
	}
}

func invalid(w http.ResponseWriter) {
	respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print("JSON response write failed")
	}
}
