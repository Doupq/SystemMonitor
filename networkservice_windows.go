//go:build windows

package main

import "changeme/internal/monitor"

// newPlatformNetworkMonitor 创建 Windows 平台网络监控器。
func newPlatformNetworkMonitor() (networkMonitor, error) {
	return monitor.NewNetworkMonitor(), nil
}
