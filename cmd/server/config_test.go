package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	const valid = `{"address":"localhost:8080","audit_file":"log","max_text_chars":20,"max_body_bytes":100,"read_seconds":1,"write_seconds":2,"idle_seconds":3,"shutdown_seconds":4}`
	t.Setenv("SMS_ADDR", "127.0.0.1:0")
	t.Setenv("SMS_AUDIT", filepath.Join(t.TempDir(), "audit.log"))
	for _, tc := range []struct {
		name, body string
		ok         bool
	}{
		{"valid_override", valid, true},
		{"invalid_json", "{", false},
		{"extra_object", valid + "{}", false},
		{"unknown_setting", strings.Replace(valid, "address", "unexpected", 1), false},
		{"invalid_size", strings.Replace(valid, ":100", ":10", 1), false},
		{"zero_timeout", strings.Replace(valid, "seconds\":1", "seconds\":0", 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.body), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := loadConfig(path)
			if (err == nil) != tc.ok {
				t.Fatalf("config err: %v", err)
			}
			if tc.ok && (cfg.Address != os.Getenv("SMS_ADDR") || cfg.AuditFile != os.Getenv("SMS_AUDIT") || cfg.MaxText != 20) {
				t.Fatal("configuration mismatch")
			}
		})
	}
}

func TestStartupFailure(t *testing.T) {
	path := filepath.Join("..", "..", "config.json")
	t.Setenv("SMS_ADDR", "")
	if _, err := loadConfig(path); err == nil {
		t.Fatal("empty address accepted")
	}
	if err := run(filepath.Join(t.TempDir(), "missing.json")); err == nil || !strings.Contains(err.Error(), "configuration:") {
		t.Fatal(err)
	}
	t.Setenv("SMS_ADDR", "127.0.0.1:invalid")
	t.Setenv("SMS_AUDIT", t.TempDir())
	if err := run(path); err == nil || !strings.Contains(err.Error(), "audit:") {
		t.Fatal(err)
	}
	t.Setenv("SMS_AUDIT", filepath.Join(t.TempDir(), "log"))
	if err := run(path); err == nil || !strings.Contains(err.Error(), "listen") {
		t.Fatal(err)
	}
}
