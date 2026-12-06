package monitor

import (
	"changeme/internal/model"
	"fmt"
	"math"
	"sync"
	"time"
)

// processCPUSnapshot 保存单个进程上一次的 CPU 采样数据。
type processCPUSnapshot struct {
	pid            int32
	createTime     int64
	cpuTimeSeconds float64
	sampledAt      time.Time
}

// ProcessCPUCalculator 负责管理进程 CPU 快照和使用率计算。
type ProcessCPUCalculator struct {
	mu              sync.Mutex
	snapshots       map[int32]processCPUSnapshot
	logicalCPUCount int
}

// NewProcessCPUCalculator 创建进程 CPU 计算器。
func NewProcessCPUCalculator(logicalCPUCount int) (*ProcessCPUCalculator, error) {
	if logicalCPUCount <= 0 {
		return nil, fmt.Errorf("逻辑处理器数量无效: %d", logicalCPUCount)
	}

	return &ProcessCPUCalculator{
		snapshots:       make(map[int32]processCPUSnapshot),
		logicalCPUCount: logicalCPUCount,
	}, nil
}

// calculateProcessCPUPercent 根据两次采样的 CPU 时间差计算进程 CPU 使用率。
// cpuTimeDelta：累计 CPU 时间增量，单位为秒。
// elapsedSeconds：实际经过时间，单位为秒。
// logicalCPUCount：系统逻辑处理器数量。
func calculateProcessCPUPercent(
	cpuTimeDelta float64,
	elapsedSeconds float64,
	logicalCPUCount int,
) float64 {
	if math.IsNaN(cpuTimeDelta) ||
		math.IsInf(cpuTimeDelta, 0) ||
		math.IsNaN(elapsedSeconds) ||
		math.IsInf(elapsedSeconds, 0) ||
		cpuTimeDelta < 0 ||
		elapsedSeconds <= 0 ||
		logicalCPUCount <= 0 {
		return 0
	}

	percent := (cpuTimeDelta / elapsedSeconds /
		float64(logicalCPUCount)) * 100

	if percent < 0 {
		return 0
	}
	if percent > 100 {
		return 100
	}

	return percent
}

// ProcessCPUSample 表示一次进程 CPU 原始采样数据。
type ProcessCPUSample = model.ProcessCPUSample

// ProcessCPUResult 表示进程 CPU 使用率计算结果。
type ProcessCPUResult struct {
	PID        int32
	CreateTime int64
	CPUPercent float64
}

// Update 根据本次采样数据计算进程 CPU 使用率。
// samples 必须包含本次采集到的完整进程列表。
// sampledAt 是本次所有进程共同的采样时刻。
func (c *ProcessCPUCalculator) Update(
	samples []ProcessCPUSample,
	sampledAt time.Time,
) []ProcessCPUResult {
	c.mu.Lock()
	defer c.mu.Unlock()

	if sampledAt.IsZero() {
		return nil
	}

	results := make([]ProcessCPUResult, 0, len(samples))
	currentSnapshots := make(map[int32]processCPUSnapshot, len(samples))
	seenPIDs := make(map[int32]struct{}, len(samples))

	for _, sample := range samples {
		// 忽略无效进程数据。
		if sample.PID <= 0 ||
			sample.CreateTime <= 0 ||
			math.IsNaN(sample.CPUTimeSeconds) ||
			math.IsInf(sample.CPUTimeSeconds, 0) ||
			sample.CPUTimeSeconds < 0 {
			continue
		}

		// 每个 PID 在一次完整采样中只应出现一次。
		if _, exists := seenPIDs[sample.PID]; exists {
			continue
		}
		seenPIDs[sample.PID] = struct{}{}

		var cpuPercent float64

		previous, exists := c.snapshots[sample.PID]

		// 只有 PID 和创建时间都一致，才认为是同一个进程。
		if exists && previous.createTime == sample.CreateTime {
			elapsed := sampledAt.Sub(previous.sampledAt).Seconds()

			// 并发采集可能导致较早完成的采样晚于较新采样进入计算器。
			// 时间戳倒退时保留旧快照，避免下一轮计算重复累计 CPU 时间。
			if elapsed <= 0 {
				currentSnapshots[sample.PID] = previous
				results = append(results, ProcessCPUResult{
					PID:        sample.PID,
					CreateTime: sample.CreateTime,
					CPUPercent: 0,
				})
				continue
			}

			cpuTimeDelta := sample.CPUTimeSeconds - previous.cpuTimeSeconds
			if cpuTimeDelta >= 0 {
				cpuPercent = calculateProcessCPUPercent(
					cpuTimeDelta,
					elapsed,
					c.logicalCPUCount,
				)
			}
		}

		// 保存本次有效时间顺序的快照。
		// CPU 累计时间回退时也更新基线，防止后续持续得到负增量。
		currentSnapshots[sample.PID] = processCPUSnapshot{
			createTime:     sample.CreateTime,
			cpuTimeSeconds: sample.CPUTimeSeconds,
			sampledAt:      sampledAt,
		}

		results = append(results, ProcessCPUResult{
			PID:        sample.PID,
			CreateTime: sample.CreateTime,
			CPUPercent: cpuPercent,
		})
	}

	// 替换旧快照，退出的进程会自动从快照中清理。
	c.snapshots = currentSnapshots

	return results
}
