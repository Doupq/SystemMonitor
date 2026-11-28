package model

// CPUInfo 表示 CPU 的基本信息和使用情况。
type CPUInfo struct {
	// Model CPU 型号名称。
	Model string `json:"model"`

	// Vendor CPU 厂商，例如 Intel、AMD。
	Vendor string `json:"vendor"`

	// PhysicalCores CPU 物理核心数。
	PhysicalCores int `json:"physicalCores"`

	// LogicalCores CPU 逻辑核心数。
	LogicalCores int `json:"logicalCores"`

	// UsagePercent CPU 总使用率，范围 0～100。
	UsagePercent float64 `json:"usagePercent"`

	// PerCoreUsage 每个逻辑核心的使用率，范围 0～100。
	PerCoreUsage []float64 `json:"perCoreUsage"`

	// FrequencyMHz CPU 信息报告的频率，单位 MHz。
	FrequencyMHz float64 `json:"frequencyMHz"`
}
