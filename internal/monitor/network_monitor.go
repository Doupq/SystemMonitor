//go:build windows

package monitor

import (
	"fmt"
	"sync"

	"changeme/internal/model"
	"changeme/internal/platform/windows"
)

// networkInfoCollector 定义网络信息采集函数，便于隔离平台采集与监控生命周期。
type networkInfoCollector func() ([]model.NetworkInfo, error)

// NetworkMonitor 负责协调网络数据采集和速率计算。
type NetworkMonitor struct {
	mu sync.RWMutex

	closed         bool
	rateCalculator *NetworkRateCalculator
	collect        networkInfoCollector
}

// NewNetworkMonitor 创建网络监控实例。
func NewNetworkMonitor() *NetworkMonitor {
	return newNetworkMonitor(windows.GetNetworkInfo)
}

// newNetworkMonitor 创建使用指定采集函数的网络监控实例。
func newNetworkMonitor(collect networkInfoCollector) *NetworkMonitor {
	return &NetworkMonitor{
		rateCalculator: NewNetworkRateCalculator(),
		collect:        collect,
	}
}

// GetNetworkInfo 获取包含实时速率的网络接口信息。
func (m *NetworkMonitor) GetNetworkInfo() ([]model.NetworkInfo, error) {
	if m == nil {
		return nil, fmt.Errorf("网络监控器未初始化")
	}

	// 采集期间持有读锁，Close 会等待正在进行的采集完成。
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return nil, fmt.Errorf("网络监控器已经关闭")
	}
	if m.rateCalculator == nil {
		return nil, fmt.Errorf("网络速率计算器未初始化")
	}
	if m.collect == nil {
		return nil, fmt.Errorf("网络信息采集函数未初始化")
	}

	infos, err := m.collect()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口信息失败: %w", err)
	}

	return m.rateCalculator.Update(infos), nil
}

// Close 关闭网络监控器并清理速率快照。
// Close 可重复调用；返回后不会再有采集操作运行。
func (m *NetworkMonitor) Close() {
	if m == nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return
	}

	m.closed = true
	if m.rateCalculator != nil {
		m.rateCalculator.Reset()
	}
}
