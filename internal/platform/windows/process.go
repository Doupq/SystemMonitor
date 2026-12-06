//go:build windows

package windows

import (
	"fmt"

	"changeme/internal/model"

	"github.com/shirou/gopsutil/v4/process"
)

// GetProcessInfo 获取当前系统的进程基本信息。
func GetProcessInfo() ([]model.ProcessInfo, error) {
	processes, err := process.Processes()
	if err != nil {
		return nil, fmt.Errorf("获取进程列表失败: %w", err)
	}

	infos := make([]model.ProcessInfo, 0, len(processes))

	for _, p := range processes {
		name, err := p.Name()
		if err != nil {
			continue
		}

		createTime, err := p.CreateTime()
		if err != nil {
			continue
		}

		// 获取可执行文件路径。
		executable, _ := p.Exe()

		// 获取进程所属用户。
		username, _ := p.Username()

		// 获取进程内存信息。
		var memoryBytes uint64
		memoryInfo, err := p.MemoryInfo()
		if err == nil && memoryInfo != nil {
			memoryBytes = memoryInfo.RSS
		}

		infos = append(infos, model.ProcessInfo{
			PID:         p.Pid,
			Status:      model.ProcessStatusUnknown,
			Name:        name,
			Executable:  executable,
			Username:    username,
			MemoryBytes: memoryBytes,
			CreateTime:  createTime,
		})
	}

	return infos, nil
}

// GetProcessCreateTime 获取指定 PID 进程的创建时间。
func GetProcessCreateTime(pid int32) (int64, error) {
	if pid <= 0 {
		return 0, fmt.Errorf("无效的进程 PID: %d", pid)
	}

	p, err := process.NewProcess(pid)
	if err != nil {
		return 0, fmt.Errorf("打开 PID 为 %d 的进程失败: %w", pid, err)
	}

	createTime, err := p.CreateTime()
	if err != nil {
		return 0, fmt.Errorf("获取 PID 为 %d 的进程创建时间失败: %w", pid, err)
	}

	return createTime, nil
}
