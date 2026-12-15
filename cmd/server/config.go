package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"strings"
	"time"
)

type config struct {
	Address   string `json:"address"`
	AuditFile string `json:"audit_file"`
	MaxText   int    `json:"max_text_chars"`
	MaxBody   int64  `json:"max_body_bytes"`
	Read      int    `json:"read_seconds"`
	Write     int    `json:"write_seconds"`
	Idle      int    `json:"idle_seconds"`
	Shutdown  int    `json:"shutdown_seconds"`
}

func loadConfig(path string) (config, error) {
	var c config
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return c, errors.New("expected one configuration object")
	}
	if addr, ok := os.LookupEnv("SMS_ADDR"); ok {
		c.Address = addr
	}
	if file, ok := os.LookupEnv("SMS_AUDIT"); ok {
		c.AuditFile = file
	}
	if strings.TrimSpace(c.Address) == "" || strings.TrimSpace(c.AuditFile) == "" {
		return c, errors.New("address and audit_file are required")
	}
	if c.MaxText <= 0 || c.MaxBody <= int64(c.MaxText) {
		return c, errors.New("invalid text or body limit")
	}
	for _, seconds := range []int{c.Read, c.Write, c.Idle, c.Shutdown} {
		if seconds <= 0 || int64(seconds) > math.MaxInt64/int64(time.Second) {
			return c, errors.New("invalid timeout in seconds")
		}
	}
	return c, nil
}
