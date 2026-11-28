//go:build windows

package windows

import (
	"testing"
)

func TestGetProcessCPUSamples(t *testing.T) {
	samples, err := GetProcessCPUSamples()
	if err != nil {
		t.Fatalf("获取进程 CPU 采样数据失败: %v", err)
	}

	if len(samples) == 0 {
		t.Fatal("没有获取到任何进程 CPU 采样数据")
	}

	t.Logf("成功获取到 %d 个进程的 CPU 采样数据", len(samples))

	validCount := 0

	for _, sample := range samples {
		if sample.PID <= 0 {
			t.Errorf("发现无效 PID: %d", sample.PID)
			continue
		}

		if sample.CreateTime <= 0 {
			t.Errorf("PID %d 的创建时间无效: %d", sample.PID, sample.CreateTime)
			continue
		}

		if sample.CPUTimeSeconds < 0 {
			t.Errorf("PID %d 的累计 CPU 时间为负数: %f", sample.PID, sample.CPUTimeSeconds)
			continue
		}

		validCount++

		if validCount <= 10 {
			t.Logf(
				"PID: %d，创建时间: %d，累计 CPU 时间: %.4f 秒",
				sample.PID,
				sample.CreateTime,
				sample.CPUTimeSeconds,
			)
		}
	}

	t.Logf("有效进程数量: %d", validCount)

	if validCount == 0 {
		t.Fatal("没有发现有效的进程 CPU 采样数据")
	}
}
