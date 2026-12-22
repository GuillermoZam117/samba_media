package main

import (
	"path/filepath"
	"testing"
)

func TestRunDefaultsSucceed(t *testing.T) {
	if err := run("", ""); err != nil {
		t.Fatalf("run() with defaults failed: %v", err)
	}
}

func TestRunMissingSpecFileFails(t *testing.T) {
	if err := run(filepath.Join(t.TempDir(), "missing.yaml"), ""); err == nil {
		t.Fatal("run() with missing spec file: want error")
	}
}
