//go:build windows

package windows

import (
	"fmt"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"

	"changeme/internal/model"
)

// GetCPUInfo 获取 Windows 设备的 CPU 信息和使用率。
func GetCPUInfo() (*model.CPUInfo, error) {
	// 获取 CPU 型号和厂商等静态信息。
	cpuInfos, err := cpu.Info()
	if err != nil {
		return nil, fmt.Errorf("获取 CPU 基本信息失败: %w", err)
	}

	// 获取逻辑核心数。
	logicalCores, err := cpu.Counts(true)
	if err != nil {
		return nil, fmt.Errorf("获取 CPU 逻辑核心数失败: %w", err)
	}

	// 获取物理核心数。
	physicalCores, err := cpu.Counts(false)
	if err != nil {
		return nil, fmt.Errorf("获取 CPU 物理核心数失败: %w", err)
	}

	info := &model.CPUInfo{
		LogicalCores:  logicalCores,
		PhysicalCores: physicalCores,
	}

	// 使用第一个 CPU 信息项填充型号、厂商和频率。
	if len(cpuInfos) > 0 {
		info.Model = strings.TrimSpace(cpuInfos[0].ModelName)
		info.Vendor = strings.TrimSpace(cpuInfos[0].VendorID)
		info.FrequencyMHz = cpuInfos[0].Mhz
	}

	// 等待一个采样周期，获取每个逻辑核心的使用率。
	perCoreUsage, err := cpu.Percent(time.Second, true)
	if err != nil {
		return nil, fmt.Errorf("获取各核心 CPU 使用率失败: %w", err)
	}

	info.PerCoreUsage = perCoreUsage

	// 通过各逻辑核心使用率的平均值计算总使用率。
	if len(perCoreUsage) > 0 {
		var total float64

		for _, usage := range perCoreUsage {
			total += usage
		}

		info.UsagePercent = total / float64(len(perCoreUsage))
	}

	return info, nil
}
