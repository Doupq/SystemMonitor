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

	// 获取网络接口详细信息。
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口详细信息失败: %w", err)
	}

	return buildNetworkInfos(stats, interfaces), nil
}

// buildNetworkInfos 将累计流量统计与接口元数据按接口名称合并。
func buildNetworkInfos(stats []net.IOCountersStat, interfaces []net.InterfaceStat) []model.NetworkInfo {
	interfaceMap := make(map[string]net.InterfaceStat, len(interfaces))
	for _, iface := range interfaces {
		interfaceMap[iface.Name] = iface
	}

	networkInfos := make([]model.NetworkInfo, 0, len(stats))
	for _, stat := range stats {
		iface, exists := interfaceMap[stat.Name]

		info := model.NetworkInfo{
			InterfaceName: stat.Name,
			BytesSent:     stat.BytesSent,
			BytesRecv:     stat.BytesRecv,
			PacketsSent:   stat.PacketsSent,
			PacketsRecv:   stat.PacketsRecv,
			ErrorsIn:      stat.Errin,
			ErrorsOut:     stat.Errout,
		}

		if exists {
			info.InterfaceIndex = iface.Index
			info.HardwareAddr = iface.HardwareAddr
			info.MTU = iface.MTU
			info.Flags = append([]string(nil), iface.Flags...)
			info.IsUp = containsFlag(iface.Flags, "up")
		}

		networkInfos = append(networkInfos, info)
	}

	return networkInfos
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
