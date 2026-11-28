package model

// MemoryInfo 表示系统物理内存的使用情况。
type MemoryInfo struct {
	// TotalBytes 物理内存总量，单位：字节。
	TotalBytes uint64 `json:"totalBytes"`

	// UsedBytes 已使用的物理内存，单位：字节。
	UsedBytes uint64 `json:"usedBytes"`

	// AvailableBytes 当前可用的物理内存，单位：字节。
	AvailableBytes uint64 `json:"availableBytes"`

	// UsagePercent 内存使用率，范围 0～100。
	UsagePercent float64 `json:"usagePercent"`
}
