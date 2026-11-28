//go:build windows

package monitor

import (
	"sync"
	"time"

	"changeme/internal/model"
)

// ProcessStatusMonitor 负责管理 Windows 进程状态检测。
type ProcessStatusMonitor struct {
	mu sync.Mutex

	// 缓存进程状态，避免每次刷新都重新检测。
	statusCache map[processIdentity]model.ProcessInfo

	// 上次执行挂起状态检测的时间。
	lastSuspendedCheck time.Time

	// 上次执行窗口响应检测的时间。
	lastRespondingCheck time.Time

	// 挂起状态检测周期。
	suspendedInterval time.Duration

	// 窗口响应检测周期。
	respondingInterval time.Duration
}

// processIdentity 使用 PID 和创建时间唯一标识进程。
type processIdentity struct {
	PID        int32
	CreateTime int64
}
