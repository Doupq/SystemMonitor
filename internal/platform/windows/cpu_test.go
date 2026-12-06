//go:build windows

package windows

import (
	"testing"
)

func TestGetCPUInfo(t *testing.T) {
	info, err := GetCPUInfo()
	if err != nil {
		t.Fatalf("获取 CPU 信息失败: %v", err)
	}

	if info == nil {
		t.Fatal("CPU 信息为空")
	}

	if info.LogicalCores <= 0 {
		t.Error("CPU 逻辑核心数无效")
	}

	if info.PhysicalCores <= 0 {
		t.Error("CPU 物理核心数无效")
	}

	if info.UsagePercent < 0 || info.UsagePercent > 100 {
		t.Errorf("CPU 总使用率超出范围: %.2f%%", info.UsagePercent)
	}

	t.Logf("CPU 型号: %s", info.Model)
	t.Logf("CPU 厂商: %s", info.Vendor)
	t.Logf("物理核心数: %d", info.PhysicalCores)
	t.Logf("逻辑核心数: %d", info.LogicalCores)
	t.Logf("CPU 总使用率: %.2f%%", info.UsagePercent)
	t.Logf("CPU 频率: %.2f MHz", info.FrequencyMHz)

	for i, usage := range info.PerCoreUsage {
		t.Logf("核心 %d 使用率: %.2f%%", i, usage)
	}
}
