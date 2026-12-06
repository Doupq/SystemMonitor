//go:build windows

package monitor

import (
	"fmt"

	"changeme/internal/model"
	"changeme/internal/platform/windows"
)

// NetworkMonitor 负责协调网络数据采集和速率计算。
type NetworkMonitor struct {
	rateCalculator *NetworkRateCalculator
}

// NewNetworkMonitor 创建网络监控实例。
func NewNetworkMonitor() *NetworkMonitor {
	return &NetworkMonitor{
		rateCalculator: NewNetworkRateCalculator(),
	}
}

// GetNetworkInfo 获取包含实时速率的网络接口信息。
func (m *NetworkMonitor) GetNetworkInfo() ([]model.NetworkInfo, error) {
	if m == nil {
		return nil, fmt.Errorf("网络监控器未初始化")
	}
	if m.rateCalculator == nil {
		return nil, fmt.Errorf("网络速率计算器未初始化")
	}

	// 获取当前网络接口的累计流量。
	infos, err := windows.GetNetworkInfo()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口信息失败: %w", err)
	}

	// 计算每个网络接口的实时发送和接收速度。
	return m.rateCalculator.Update(infos), nil
}
