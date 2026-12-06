//go:build windows

package windows

import (
	"testing"
)

func TestGetDiskInfo(t *testing.T) {
	infos, err := GetDiskInfo()
	if err != nil {
		t.Fatalf("获取磁盘信息失败: %v", err)
	}

	if len(infos) == 0 {
		t.Fatal("没有获取到任何磁盘分区")
	}

	for i, info := range infos {
		if info.TotalBytes == 0 {
			t.Errorf("分区 %s 的总容量为 0", info.Mountpoint)
		}

		if info.UsedBytes > info.TotalBytes {
			t.Errorf(
				"分区 %s 已使用容量超过总容量: %d > %d",
				info.Mountpoint,
				info.UsedBytes,
				info.TotalBytes,
			)
		}

		if info.FreeBytes > info.TotalBytes {
			t.Errorf(
				"分区 %s 可用容量超过总容量: %d > %d",
				info.Mountpoint,
				info.FreeBytes,
				info.TotalBytes,
			)
		}

		if info.UsagePercent < 0 || info.UsagePercent > 100 {
			t.Errorf(
				"分区 %s 使用率超出范围: %.2f%%",
				info.Mountpoint,
				info.UsagePercent,
			)
		}

		t.Logf("磁盘分区 %d", i+1)
		t.Logf("设备名称: %s", info.Device)
		t.Logf("挂载路径: %s", info.Mountpoint)
		t.Logf("文件系统: %s", info.Filesystem)
		t.Logf("总容量: %.2f GB", float64(info.TotalBytes)/1024/1024/1024)
		t.Logf("已使用: %.2f GB", float64(info.UsedBytes)/1024/1024/1024)
		t.Logf("可用容量: %.2f GB", float64(info.FreeBytes)/1024/1024/1024)
		t.Logf("使用率: %.2f%%", info.UsagePercent)
	}
}
