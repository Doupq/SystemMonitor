//go:build windows

package windows

import (
	"fmt"
	"math"

	"changeme/internal/model"

	"github.com/shirou/gopsutil/v4/process"
)

// GetProcessCPUSamples 获取当前系统所有可读取进程的累计 CPU 时间。
func GetProcessCPUSamples() ([]model.ProcessCPUSample, error) {
	processes, err := process.Processes()
	if err != nil {
		return nil, fmt.Errorf("获取进程列表失败: %w", err)
	}

	samples := make([]model.ProcessCPUSample, 0, len(processes))

	for _, p := range processes {
		// 获取进程创建时间，用于识别 PID 复用。
		createTime, err := p.CreateTime()
		if err != nil || createTime <= 0 {
			continue
		}

		// 获取进程累计 CPU 时间。
		times, err := p.Times()
		if err != nil || times == nil {
			continue
		}

		// 用户态时间与内核态时间相加。
		cpuTimeSeconds := times.User + times.System

		if math.IsNaN(cpuTimeSeconds) ||
			math.IsInf(cpuTimeSeconds, 0) ||
			cpuTimeSeconds < 0 {
			continue
		}

		samples = append(samples, model.ProcessCPUSample{
			PID:            p.Pid,
			CreateTime:     createTime,
			CPUTimeSeconds: cpuTimeSeconds,
		})
	}

	return samples, nil
}
