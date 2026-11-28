//go:build windows

package windows

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/disk"

	"changeme/internal/model"
)

// GetDiskInfo 获取 Windows 设备的磁盘分区信息。
func GetDiskInfo() ([]model.DiskInfo, error) {
	// 获取所有磁盘分区。
	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, fmt.Errorf("获取磁盘分区信息失败: %w", err)
	}

	var diskInfos []model.DiskInfo

	for _, partition := range partitions {
		// 获取当前分区的容量信息。
		usage, err := disk.Usage(partition.Mountpoint)
		if err != nil {
			// 单个分区读取失败时，跳过该分区，继续采集其他分区。
			continue
		}

		info := model.DiskInfo{
			Device:       partition.Device,
			Mountpoint:   partition.Mountpoint,
			Filesystem:   partition.Fstype,
			TotalBytes:   usage.Total,
			UsedBytes:    usage.Used,
			FreeBytes:    usage.Free,
			UsagePercent: usage.UsedPercent,
		}

		diskInfos = append(diskInfos, info)
	}

	return diskInfos, nil
}
