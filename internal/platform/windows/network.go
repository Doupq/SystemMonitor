//go:build windows

package windows

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/net"

	"changeme/internal/model"
)

// GetNetworkInfo 获取 Windows 设备的网络接口信息。
func GetNetworkInfo() ([]model.NetworkInfo, error) {
	// 获取所有网络接口的累计流量统计。
	stats, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("获取网络接口统计信息失败: %w", err)
	}

	// 获取网络接口状态。
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口状态失败: %w", err)
	}

	// 建立网络接口名称与状态的对应关系。
	statusMap := make(map[string]bool, len(interfaces))

	for _, iface := range interfaces {
		statusMap[iface.Name] = len(iface.Flags) > 0 && containsFlag(iface.Flags, "up")
	}

	var networkInfos []model.NetworkInfo

	for _, stat := range stats {
		info := model.NetworkInfo{
			InterfaceName: stat.Name,
			BytesSent:     stat.BytesSent,
			BytesRecv:     stat.BytesRecv,
			PacketsSent:   stat.PacketsSent,
			PacketsRecv:   stat.PacketsRecv,
			ErrorsIn:      stat.Errin,
			ErrorsOut:     stat.Errout,
			IsUp:          statusMap[stat.Name],
		}

		networkInfos = append(networkInfos, info)
	}

	return networkInfos, nil
}

// containsFlag 判断网络接口是否包含指定状态标记。
func containsFlag(flags []string, target string) bool {
	for _, flag := range flags {
		if flag == target {
			return true
		}
	}

	return false
}
