//go:build windows

package windows

import (
	"testing"
)

func TestGetMemoryInfo(t *testing.T) {
	info, err := GetMemoryInfo()
	if err != nil {
		t.Fatalf("获取内存信息失败: %v", err)
	}

	if info == nil {
		t.Fatal("内存信息为空")
	}

	if info.TotalBytes == 0 {
		t.Error("物理内存总量为 0")
	}

	if info.UsedBytes > info.TotalBytes {
		t.Errorf("已使用内存超过总内存: %d > %d", info.UsedBytes, info.TotalBytes)
	}

	if info.AvailableBytes > info.TotalBytes {
		t.Errorf("可用内存超过总内存: %d > %d", info.AvailableBytes, info.TotalBytes)
	}

	if info.UsagePercent < 0 || info.UsagePercent > 100 {
		t.Errorf("内存使用率超出范围: %.2f%%", info.UsagePercent)
	}

	t.Logf("物理内存总量: %.2f GB", float64(info.TotalBytes)/1024/1024/1024)
	t.Logf("已使用内存: %.2f GB", float64(info.UsedBytes)/1024/1024/1024)
	t.Logf("可用内存: %.2f GB", float64(info.AvailableBytes)/1024/1024/1024)
	t.Logf("内存使用率: %.2f%%", info.UsagePercent)
}
