//go:build windows

package monitor

import (
	"math"

	"changeme/internal/model"
)

// CalculateProcessMemoryPercent 计算进程内存占系统物理内存的百分比。
func CalculateProcessMemoryPercent(
	processMemoryBytes uint64,
	totalMemoryBytes uint64,
) float64 {
	if totalMemoryBytes == 0 {
		return 0
	}

	percent := (float64(processMemoryBytes) / float64(totalMemoryBytes)) * 100

	if math.IsNaN(percent) || math.IsInf(percent, 0) {
		return 0
	}

	if percent < 0 {
		return 0
	}

	if percent > 100 {
		return 100
	}

	return percent
}

// UpdateProcessMemoryPercent 更新进程列表中的内存使用百分比。
func UpdateProcessMemoryPercent(
	processInfos []model.ProcessInfo,
	memoryInfo model.MemoryInfo,
) {
	for i := range processInfos {
		processInfos[i].MemoryPercent = CalculateProcessMemoryPercent(
			processInfos[i].MemoryBytes,
			memoryInfo.TotalBytes,
		)
	}
}
