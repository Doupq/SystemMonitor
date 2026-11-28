package model

// DiskInfo 表示一个磁盘分区或挂载点的使用情况。
type DiskInfo struct {
	// Device 设备名称，例如 C:\ 或 /dev/sda1。
	Device string `json:"device"`

	// Mountpoint 分区挂载点，例如 C:\ 或 /home。
	Mountpoint string `json:"mountpoint"`

	// Filesystem 文件系统类型，例如 NTFS、ext4、APFS。
	Filesystem string `json:"filesystem"`

	// TotalBytes 分区总容量，单位：字节。
	TotalBytes uint64 `json:"totalBytes"`

	// UsedBytes 已使用容量，单位：字节。
	UsedBytes uint64 `json:"usedBytes"`

	// FreeBytes 可用容量，单位：字节。
	FreeBytes uint64 `json:"freeBytes"`

	// UsagePercent 分区使用率，范围 0～100。
	UsagePercent float64 `json:"usagePercent"`
}
