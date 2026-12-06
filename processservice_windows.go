//go:build windows

package main

import (
	"changeme/internal/monitor"
)

// newPlatformProcessMonitor 创建 Windows 平台进程监控器。
func newPlatformProcessMonitor() (processMonitor, error) {
	return monitor.NewProcessMonitor()
}
