//go:build windows

package monitor

import (
	"math"
	"testing"

	"changeme/internal/model"
)

// TestCalculateProcessMemoryPercent 测试单个进程内存百分比计算。
func TestCalculateProcessMemoryPercent(t *testing.T) {
	tests := []struct {
		name          string
		processMemory uint64
		totalMemory   uint64
		expected      float64
	}{
		{
			name:          "512MB占用32GB",
			processMemory: 512 * 1024 * 1024,
			totalMemory:   32 * 1024 * 1024 * 1024,
			expected:      1.5625,
		},
		{
			name:          "1GB占用32GB",
			processMemory: 1024 * 1024 * 1024,
			totalMemory:   32 * 1024 * 1024 * 1024,
			expected:      3.125,
		},
		{
			name:          "进程内存为0",
			processMemory: 0,
			totalMemory:   32 * 1024 * 1024 * 1024,
			expected:      0,
		},
		{
			name:          "系统总内存为0",
			processMemory: 512 * 1024 * 1024,
			totalMemory:   0,
			expected:      0,
		},
		{
			name:          "进程内存超过系统总内存",
			processMemory: 40 * 1024 * 1024 * 1024,
			totalMemory:   32 * 1024 * 1024 * 1024,
			expected:      100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := CalculateProcessMemoryPercent(
				tt.processMemory,
				tt.totalMemory,
			)

			if math.Abs(actual-tt.expected) > 0.0001 {
				t.Errorf(
					"计算结果错误，期望: %.4f%%，实际: %.4f%%",
					tt.expected,
					actual,
				)
			}
		})
	}
}

// TestUpdateProcessMemoryPercent 测试批量更新进程内存百分比。
func TestUpdateProcessMemoryPercent(t *testing.T) {
	processInfos := []model.ProcessInfo{
		{
			PID:         1001,
			Name:        "test1.exe",
			MemoryBytes: 512 * 1024 * 1024,
		},
		{
			PID:         1002,
			Name:        "test2.exe",
			MemoryBytes: 1024 * 1024 * 1024,
		},
		{
			PID:         1003,
			Name:        "test3.exe",
			MemoryBytes: 0,
		},
	}

	memoryInfo := model.MemoryInfo{
		TotalBytes: 32 * 1024 * 1024 * 1024,
	}

	UpdateProcessMemoryPercent(processInfos, memoryInfo)

	expected := []float64{1.5625, 3.125, 0}

	for i, process := range processInfos {
		if math.Abs(process.MemoryPercent-expected[i]) > 0.0001 {
			t.Errorf(
				"PID %d 内存百分比错误，期望: %.4f%%，实际: %.4f%%",
				process.PID,
				expected[i],
				process.MemoryPercent,
			)
		}
	}

	t.Logf("成功验证 %d 个进程的内存百分比", len(processInfos))
}
