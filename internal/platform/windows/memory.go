//go:build windows

package windows

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/mem"

	"changeme/internal/model"
)

// GetMemoryInfo 获取 Windows 设备的物理内存信息。
func GetMemoryInfo() (*model.MemoryInfo, error) {
	// 获取虚拟内存统计信息。
	memory, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("获取物理内存信息失败: %w", err)
	}

	info := &model.MemoryInfo{
		TotalBytes:     memory.Total,
		UsedBytes:      memory.Used,
		AvailableBytes: memory.Available,
		UsagePercent:   memory.UsedPercent,
	}

	return info, nil
}
