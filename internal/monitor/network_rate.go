package monitor

import (
	"time"

	"changeme/internal/model"
)

// networkSnapshot 保存上一次网络采样数据。
type networkSnapshot struct {
	bytesSent uint64
	bytesRecv uint64
	sampledAt time.Time
}

// NetworkRateCalculator 负责计算网络接口的实时传输速率。
type NetworkRateCalculator struct {
	snapshots map[string]networkSnapshot
}

// NewNetworkRateCalculator 创建网络速率计算器。
func NewNetworkRateCalculator() *NetworkRateCalculator {
	return &NetworkRateCalculator{
		snapshots: make(map[string]networkSnapshot),
	}
}

// Update 根据本次和上次采样数据计算网络速率。
// 第一次采样只保存数据，速率为 0。
func (c *NetworkRateCalculator) Update(infos []model.NetworkInfo) []model.NetworkInfo {
	now := time.Now()

	for i := range infos {
		info := &infos[i]

		previous, exists := c.snapshots[info.InterfaceName]

		if exists {
			elapsed := now.Sub(previous.sampledAt).Seconds()

			// 只有采样间隔有效且累计流量没有回退时才计算速率。
			if elapsed > 0 &&
				info.BytesSent >= previous.bytesSent &&
				info.BytesRecv >= previous.bytesRecv {

				info.SendRate = float64(info.BytesSent-previous.bytesSent) / elapsed
				info.ReceiveRate = float64(info.BytesRecv-previous.bytesRecv) / elapsed
			}
		}

		// 更新当前接口的采样记录。
		c.snapshots[info.InterfaceName] = networkSnapshot{
			bytesSent: info.BytesSent,
			bytesRecv: info.BytesRecv,
			sampledAt: now,
		}
	}

	return infos
}
