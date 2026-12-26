package main

import (
	"log/slog"
	"testing"
)

func TestNewLoggerEnvAndLevel(t *testing.T) {
	cases := []struct {
		env, logLevel string
		wantJSON      bool
	}{
		{"development", "", false},
		{"production", "", true},
		{"development", "debug", false},
		{"production", "warn", true},
		{"production", "error", true},
	}
	for _, c := range cases {
		t.Setenv("LOG_LEVEL", c.logLevel)
		l := newLogger(c.env)
		_, ok := l.Handler().(*slog.JSONHandler)
		if ok != c.wantJSON {
			t.Fatalf("newLogger(env=%s, LOG_LEVEL=%s) handler JSON=%v, want %v", c.env, c.logLevel, ok, c.wantJSON)
		}
	}
}
