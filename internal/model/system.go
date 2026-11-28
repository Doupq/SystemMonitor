package model

// SystemInfo 表示当前设备的基本系统信息。
type SystemInfo struct {
	// Hostname 设备主机名。
	Hostname string `json:"hostname"`

	// OS 操作系统类型，例如 windows、linux、darwin。
	OS string `json:"os"`

	// Platform 操作系统平台名称，例如 Windows 11、Ubuntu。
	Platform string `json:"platform"`

	// PlatformVersion 操作系统版本。
	PlatformVersion string `json:"platformVersion"`

	// Architecture 系统 CPU 架构，例如 amd64、arm64。
	Architecture string `json:"architecture"`

	// Uptime 系统运行时间，单位：秒。
	Uptime uint64 `json:"uptime"`

	// BootTime 系统启动时间，Unix 时间戳，单位：秒。
	BootTime uint64 `json:"bootTime"`
}
