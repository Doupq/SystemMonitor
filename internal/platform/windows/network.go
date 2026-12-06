//go:build windows

package windows

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/net"

	"changeme/internal/model"
)

// GetNetworkInfo 获取 Windows 设备的网络接口信息。
func GetNetworkInfo() ([]model.NetworkInfo, error) {
	stats, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("获取网络接口统计信息失败: %w", err)
	}

	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口详细信息失败: %w", err)
	}

	return buildNetworkInfos(stats, interfaces), nil
}

// buildNetworkInfos 合并流量统计和接口元数据。
// 以接口列表为基础，因此禁用或断开的接口即使没有流量计数也会返回。
func buildNetworkInfos(stats []net.IOCountersStat, interfaces []net.InterfaceStat) []model.NetworkInfo {
	statsByName := make(map[string]net.IOCountersStat, len(stats))
	for _, stat := range stats {
		if _, exists := statsByName[stat.Name]; !exists {
			statsByName[stat.Name] = stat
		}
	}

	networkInfos := make([]model.NetworkInfo, 0, len(stats)+len(interfaces))
	seen := make(map[string]struct{}, len(stats)+len(interfaces))

	for _, iface := range interfaces {
		if _, exists := seen[iface.Name]; exists {
			continue
		}
		seen[iface.Name] = struct{}{}

		stat := statsByName[iface.Name]
		networkInfos = append(networkInfos, model.NetworkInfo{
			InterfaceName:  iface.Name,
			InterfaceIndex: iface.Index,
			HardwareAddr:   iface.HardwareAddr,
			MTU:             iface.MTU,
			Flags:           append([]string(nil), iface.Flags...),
			BytesSent:       stat.BytesSent,
			BytesRecv:       stat.BytesRecv,
			PacketsSent:     stat.PacketsSent,
			PacketsRecv:     stat.PacketsRecv,
			ErrorsIn:        stat.Errin,
			ErrorsOut:       stat.Errout,
			IsUp:            containsFlag(iface.Flags, "up"),
		})
	}

	// 保留无法匹配到接口元数据的统计项，避免丢失平台提供的计数数据。
	for _, stat := range stats {
		if _, exists := seen[stat.Name]; exists {
			continue
		}
		seen[stat.Name] = struct{}{}

		networkInfos = append(networkInfos, model.NetworkInfo{
			InterfaceName: stat.Name,
			BytesSent:     stat.BytesSent,
			BytesRecv:     stat.BytesRecv,
			PacketsSent:   stat.PacketsSent,
			PacketsRecv:   stat.PacketsRecv,
			ErrorsIn:      stat.Errin,
			ErrorsOut:     stat.Errout,
		})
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
