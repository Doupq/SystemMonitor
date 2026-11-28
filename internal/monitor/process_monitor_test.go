//go:build windows

package monitor

import (
	"testing"
	"time"
)

// TestProcessMonitor 验证进程监控器的连续采样功能。
func TestProcessMonitor(t *testing.T) {
	monitor, err := NewProcessMonitor()
	if err != nil {
		t.Fatalf("创建进程监控器失败: %v", err)
	}

	// 第一次采样。
	firstResults, err := monitor.GetProcessInfo()
	if err != nil {
		t.Fatalf("第一次获取进程信息失败: %v", err)
	}

	if len(firstResults) == 0 {
		t.Fatal("第一次采样没有获取到进程")
	}

	t.Logf("第一次采样获取到 %d 个进程", len(firstResults))

	// 首次采样应建立快照，CPU 使用率为 0。
	for _, process := range firstResults {
		if process.CPUPercent != 0 {
			t.Errorf(
				"首次采样的进程 CPU 使用率应为 0，PID: %d，实际: %.2f%%",
				process.PID,
				process.CPUPercent,
			)
		}
	}

	// 等待约 1 秒，再进行第二次采样。
	time.Sleep(time.Second)

	secondResults, err := monitor.GetProcessInfo()
	if err != nil {
		t.Fatalf("第二次获取进程信息失败: %v", err)
	}

	if len(secondResults) == 0 {
		t.Fatal("第二次采样没有获取到进程")
	}

	t.Logf("第二次采样获取到 %d 个进程", len(secondResults))

	// 检查 CPU 使用率范围。
	for _, process := range secondResults {
		if process.CPUPercent < 0 || process.CPUPercent > 100 {
			t.Errorf(
				"进程 CPU 使用率超出范围，PID: %d，使用率: %.2f%%",
				process.PID,
				process.CPUPercent,
			)
		}

		if process.MemoryPercent < 0 || process.MemoryPercent > 100 {
			t.Errorf(
				"进程内存百分比超出范围，PID: %d，使用率: %.4f%%",
				process.PID,
				process.MemoryPercent,
			)
		}
	}

	// 输出前 10 个进程的采样结果。
	for i, process := range secondResults {
		if i >= 10 {
			break
		}

		t.Logf(
			"PID: %d，进程: %s，CPU: %.2f%%，内存: %.2f MB，内存占比: %.4f%%",
			process.PID,
			process.Name,
			process.CPUPercent,
			float64(process.MemoryBytes)/(1024*1024),
			process.MemoryPercent,
		)
	}
}
