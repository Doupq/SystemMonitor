//go:build windows

package monitor

import (
	"fmt"
	"time"

	"changeme/internal/model"
	"changeme/internal/platform/windows"

	"github.com/shirou/gopsutil/v4/cpu"
)

// ProcessMonitor 负责采集进程信息并计算 CPU、内存和状态信息。
type ProcessMonitor struct {
	cpuCalculator *ProcessCPUCalculator
	statusMonitor *ProcessStatusMonitor
}

// NewProcessMonitor 创建进程监控器。
func NewProcessMonitor() (*ProcessMonitor, error) {
	// 自动获取当前系统逻辑处理器数量。
	logicalCPUCount, err := cpu.Counts(true)
	if err != nil {
		return nil, fmt.Errorf("获取逻辑处理器数量失败: %w", err)
	}

	calculator, err := NewProcessCPUCalculator(logicalCPUCount)
	if err != nil {
		return nil, fmt.Errorf("创建进程 CPU 计算器失败: %w", err)
	}

	return &ProcessMonitor{
		cpuCalculator: calculator,
		statusMonitor: NewProcessStatusMonitor(),
	}, nil
}

// GetProcessInfo 获取进程信息，并计算 CPU、内存和状态信息。
func (m *ProcessMonitor) GetProcessInfo() ([]model.ProcessInfo, error) {
	// 获取进程基本信息。
	processInfos, err := windows.GetProcessInfo()
	if err != nil {
		return nil, fmt.Errorf("获取进程基本信息失败: %w", err)
	}

	// 获取进程累计 CPU 时间。
	cpuSamples, err := windows.GetProcessCPUSamples()
	if err != nil {
		return nil, fmt.Errorf("获取进程 CPU 采样数据失败: %w", err)
	}

	// 在 CPU 原始数据采集完成后记录采样时间。
	sampledAt := time.Now()

	// 计算进程 CPU 使用率。
	cpuResults := m.cpuCalculator.Update(cpuSamples, sampledAt)

	// 使用 PID 和创建时间作为联合索引。
	type processKey struct {
		pid        int32
		createTime int64
	}

	cpuUsageMap := make(map[processKey]float64, len(cpuResults))

	for _, result := range cpuResults {
		key := processKey{
			pid:        result.PID,
			createTime: result.CreateTime,
		}
		cpuUsageMap[key] = result.CPUPercent
	}

	// 将 CPU 使用率合并到进程基本信息。
	for i := range processInfos {
		key := processKey{
			pid:        processInfos[i].PID,
			createTime: processInfos[i].CreateTime,
		}
		processInfos[i].CPUPercent = cpuUsageMap[key]
	}

	// 获取系统物理内存信息。
	memoryInfo, err := windows.GetMemoryInfo()
	if err != nil {
		return nil, fmt.Errorf("获取系统内存信息失败: %w", err)
	}

	if memoryInfo == nil {
		return nil, fmt.Errorf("获取系统内存信息失败: 返回的数据为空")
	}

	// 计算并更新所有进程的内存使用百分比。
	UpdateProcessMemoryPercent(processInfos, *memoryInfo)

	// 更新进程挂起状态和 GUI 响应状态。
	if m.statusMonitor != nil {
		m.statusMonitor.Update(processInfos)
	}

	return processInfos, nil
}

// Close 关闭进程监控器。
//
// Close 可以重复调用。
// 返回时，进程状态监控器的所有 Worker 均已退出。
func (m *ProcessMonitor) Close() {
	if m == nil || m.statusMonitor == nil {
		return
	}

	m.statusMonitor.Close()
}
