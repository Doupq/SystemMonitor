package monitor

import (
	"sync"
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
	mu        sync.Mutex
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
	return c.updateAt(infos, time.Now())
}

// Reset 清空所有接口采样快照。
func (c *NetworkRateCalculator) Reset() {
	if c == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.snapshots = make(map[string]networkSnapshot)
}

// updateAt 使用指定采样时间更新速率，便于稳定测试时间边界。
func (c *NetworkRateCalculator) updateAt(infos []model.NetworkInfo, sampledAt time.Time) []model.NetworkInfo {
	if c == nil {
		for i := range infos {
			infos[i].SendRate = 0
			infos[i].ReceiveRate = 0
		}
		return infos
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.snapshots == nil {
		c.snapshots = make(map[string]networkSnapshot)
	}

	// 只保留本次实际出现的接口，避免接口被移除后快照永久累积。
	nextSnapshots := make(map[string]networkSnapshot, len(infos))
	seen := make(map[string]struct{}, len(infos))
	result := make([]model.NetworkInfo, 0, len(infos))

	for _, current := range infos {
		// 同一批次同名接口只处理第一条，避免重复计算并覆盖快照。
		if _, exists := seen[current.InterfaceName]; exists {
			continue
		}
		seen[current.InterfaceName] = struct{}{}

		current.SendRate = 0
		current.ReceiveRate = 0

		previous, exists := c.snapshots[current.InterfaceName]
		if !exists {
			nextSnapshots[current.InterfaceName] = networkSnapshot{
				bytesSent: current.BytesSent,
				bytesRecv: current.BytesRecv,
				sampledAt: sampledAt,
			}
			result = append(result, current)
			continue
		}

		elapsed := sampledAt.Sub(previous.sampledAt).Seconds()
		if elapsed <= 0 {
			// 时间戳倒退或相同：保留较新的快照，避免后续速率被错误放大。
			nextSnapshots[current.InterfaceName] = previous
			result = append(result, current)
			continue
		}

		// 上传和下载计数器独立计算：一个方向回退不应影响另一个方向。
		if current.BytesSent >= previous.bytesSent {
			current.SendRate = float64(current.BytesSent-previous.bytesSent) / elapsed
		}
		if current.BytesRecv >= previous.bytesRecv {
			current.ReceiveRate = float64(current.BytesRecv-previous.bytesRecv) / elapsed
		}

		// 即使任一计数器回退，也更新两个方向的基线；下一次采样即可恢复正常计算。
		nextSnapshots[current.InterfaceName] = networkSnapshot{
			bytesSent: current.BytesSent,
			bytesRecv: current.BytesRecv,
			sampledAt: sampledAt,
		}
		result = append(result, current)
	}

	c.snapshots = nextSnapshots
	return result
}
