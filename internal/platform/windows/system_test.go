//go:build windows

package windows

import (
	"testing"
)

func TestGetSystemInfo(t *testing.T) {
	info, err := GetSystemInfo()
	if err != nil {
		t.Fatalf("获取系统信息失败: %v", err)
	}

	if info == nil {
		t.Fatal("系统信息为空")
	}

	if info.Hostname == "" {
		t.Error("主机名为空")
	}

	t.Logf("主机名: %s", info.Hostname)
	t.Logf("操作系统: %s", info.OS)
	t.Logf("平台名称: %s", info.Platform)
	t.Logf("平台版本: %s", info.PlatformVersion)
	t.Logf("系统架构: %s", info.Architecture)
	t.Logf("运行时间: %d 秒", info.Uptime)
	t.Logf("启动时间: %d", info.BootTime)
}
