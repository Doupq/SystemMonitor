//go:build windows

package windows

import (
	"fmt"
	"strings"

	"github.com/shirou/gopsutil/v4/host"

	"changeme/internal/model"
)

// GetSystemInfo 获取当前 Windows 设备的基本系统信息。
func GetSystemInfo() (*model.SystemInfo, error) {
	// 获取主机信息。
	hostInfo, err := host.Info()
	if err != nil {
		return nil, fmt.Errorf("获取主机信息失败: %w", err)
	}

	// 转换为统一的数据模型。
	info := &model.SystemInfo{
		Hostname:        hostInfo.Hostname,
		OS:              hostInfo.OS,
		Platform:        hostInfo.Platform,
		PlatformVersion: hostInfo.PlatformVersion,
		Architecture:    normalizeArchitecture(hostInfo.KernelArch),
		Uptime:          hostInfo.Uptime,
		BootTime:        hostInfo.BootTime,
	}

	return info, nil
}

// normalizeArchitecture 统一 CPU 架构名称。
func normalizeArchitecture(arch string) string {
	switch strings.ToLower(arch) {
	case "x86_64", "x86-64", "amd64":
		return "amd64"
	case "aarch64", "arm64":
		return "arm64"
	default:
		return arch
	}
}
