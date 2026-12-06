//go:build !windows

package main

import (
	"fmt"

	"changeme/internal/model"
)

// unsupportedProcessMonitor 表示当前平台尚未实现进程监控。
type unsupportedProcessMonitor struct{}

// GetProcessInfo 返回当前平台暂不支持的错误。
func (m *unsupportedProcessMonitor) GetProcessInfo() ([]model.ProcessInfo, error) {
	return nil, fmt.Errorf("当前平台暂不支持进程监控")
}

// Close 关闭占位监控器。
func (m *unsupportedProcessMonitor) Close() {
}

// newPlatformProcessMonitor 创建当前平台的占位监控器。
func newPlatformProcessMonitor() (processMonitor, error) {
	return &unsupportedProcessMonitor{}, nil
}
