//go:build !windows

package main

import (
	"errors"
	"log/slog"

	"github.com/sambamedia/samba-media/agent/internal/agent"
)

var errWindowsServiceUnsupported = errors.New("Windows service management is only supported on Windows")

func isWindowsService() bool { return false }

func installPlatformService(serviceInstallOptions) error { return errWindowsServiceUnsupported }

func uninstallPlatformService() error { return errWindowsServiceUnsupported }

func runPlatformService(agent.Config, *slog.Logger) error { return errWindowsServiceUnsupported }
