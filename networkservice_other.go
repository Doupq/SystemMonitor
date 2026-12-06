//go:build !windows

package main

import (
	"fmt"

	"changeme/internal/model"
)

// unsupportedNetworkMonitor 表示当前平台尚未实现网络监控。
type unsupportedNetworkMonitor struct{}

// GetNetworkInfo 返回当前平台暂不支持的错误。
func (m *unsupportedNetworkMonitor) GetNetworkInfo() ([]model.NetworkInfo, error) {
	return nil, fmt.Errorf("当前平台暂不支持网络监控")
}

// Close 关闭占位监控器。
func (m *unsupportedNetworkMonitor) Close() {
}

// newPlatformNetworkMonitor 创建当前平台的占位网络监控器。
func newPlatformNetworkMonitor() (networkMonitor, error) {
	return &unsupportedNetworkMonitor{}, nil
}
