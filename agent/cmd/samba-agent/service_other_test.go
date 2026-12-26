//go:build !windows

package main

import (
	"errors"
	"log/slog"
	"testing"

	"github.com/sambamedia/samba-media/agent/internal/agent"
)

func TestWindowsServiceUnsupportedOnNonWindows(t *testing.T) {
	if isWindowsService() {
		t.Fatal("isWindowsService() = true on non-Windows")
	}
	if err := installPlatformService(serviceInstallOptions{}); !errors.Is(err, errWindowsServiceUnsupported) {
		t.Fatalf("installPlatformService err = %v", err)
	}
	if err := uninstallPlatformService(); !errors.Is(err, errWindowsServiceUnsupported) {
		t.Fatalf("uninstallPlatformService err = %v", err)
	}
	if err := runPlatformService(agent.Config{}, slog.Default()); !errors.Is(err, errWindowsServiceUnsupported) {
		t.Fatalf("runPlatformService err = %v", err)
	}
}
