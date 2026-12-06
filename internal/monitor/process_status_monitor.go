//go:build windows

package monitor

import (
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"changeme/internal/model"
	"changeme/internal/platform/windows"
)

// ProcessStatusMonitor 负责管理 Windows 进程状态检测。
type ProcessStatusMonitor struct {
	updateMu         sync.Mutex
	mu               sync.Mutex
	nextProcessIndex int

	statusCache map[processIdentity]*processStatusCache

	suspendedInterval  time.Duration
	respondingInterval time.Duration

	// 以下函数用于注入检测依赖，便于进行并发测试。
	getProcessCreateTimeFn  func(int32) (int64, error)
	checkSuspendedStatusFn  func(int32) (*bool, error)
	checkRespondingStatusFn func(int32) (*bool, error)

	// 状态检测任务队列。
	taskQueue chan processStatusTask

	// 工作池关闭信号。
	stopCh chan struct{}

	// 等待工作池中的任务退出。
	workerWG sync.WaitGroup

	closeOnce sync.Once
}

// processIdentity 使用 PID 和创建时间唯一标识进程。
type processIdentity struct {
	PID        int32
	CreateTime int64
}

// processStatusTask 表示一个进程状态检测任务。
type processStatusTask struct {
	identity processIdentity
	cache    *processStatusCache

	// true 表示检测挂起状态，false 表示检测 GUI 响应状态。
	checkSuspended bool
}

// processStatusCache 保存单个进程的状态检测结果。
type processStatusCache struct {
	// 进程是否处于挂起状态。
	isSuspended *bool

	// GUI 窗口是否正在响应。
	isResponding *bool

	// 上次执行挂起状态检测的时间。
	lastSuspendedCheck time.Time

	// 上次执行 GUI 响应检测的时间。
	lastRespondingCheck time.Time

	// 挂起状态检测是否正在执行。
	suspendedChecking bool

	// GUI 响应状态检测是否正在执行。
	respondingChecking bool
}

// NewProcessStatusMonitor 创建 Windows 进程状态监控器。
func NewProcessStatusMonitor() *ProcessStatusMonitor {
	m := &ProcessStatusMonitor{
		statusCache:        make(map[processIdentity]*processStatusCache),
		suspendedInterval:  3 * time.Second,
		respondingInterval: 5 * time.Second,
		taskQueue:          make(chan processStatusTask, 128),
		stopCh:             make(chan struct{}),

		getProcessCreateTimeFn: windows.GetProcessCreateTime,
	}

	m.checkSuspendedStatusFn = m.checkSuspendedStatus
	m.checkRespondingStatusFn = m.checkRespondingStatus

	// 创建 4 个固定 worker。
	const workerCount = 4

	m.workerWG.Add(workerCount)

	for i := 0; i < workerCount; i++ {
		go m.worker()
	}

	return m
}

// checkSuspendedStatus 检测单个进程是否处于挂起状态。
func (m *ProcessStatusMonitor) checkSuspendedStatus(
	pid int32,
) (*bool, error) {
	if pid <= 0 {
		return nil, fmt.Errorf("无效的进程 PID: %d", pid)
	}

	return windows.GetProcessSuspendedStatus(uint32(pid))
}

// checkRespondingStatus 检测单个进程的 GUI 窗口是否响应。
func (m *ProcessStatusMonitor) checkRespondingStatus(
	pid int32,
) (*bool, error) {
	if pid <= 0 {
		return nil, fmt.Errorf("无效的进程 PID: %d", pid)
	}

	return windows.GetProcessRespondingStatus(uint32(pid))
}

// getOrCreateCache 获取进程状态缓存，不存在时创建。
// 调用方必须已经持有 m.mu。
func (m *ProcessStatusMonitor) getOrCreateCache(
	identity processIdentity,
) *processStatusCache {
	cache, exists := m.statusCache[identity]
	if exists {
		return cache
	}

	cache = &processStatusCache{}
	m.statusCache[identity] = cache

	return cache
}

// cloneBool 复制 bool 指针，避免缓存与外部共享指针。
func cloneBool(value *bool) *bool {
	if value == nil {
		return nil
	}

	result := *value
	return &result
}

// GetProcessStatus 获取指定进程的缓存状态。
func (m *ProcessStatusMonitor) GetProcessStatus(
	pid int32,
	createTime int64,
) (*bool, *bool) {
	identity := processIdentity{
		PID:        pid,
		CreateTime: createTime,
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	cache, exists := m.statusCache[identity]
	if !exists {
		return nil, nil
	}

	return cloneBool(cache.isSuspended), cloneBool(cache.isResponding)
}

// updateSuspendedStatus 提交进程挂起状态检测任务。
func (m *ProcessStatusMonitor) updateSuspendedStatus(
	identity processIdentity,
	now time.Time,
) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 工作池已关闭，不再提交任务。
	select {
	case <-m.stopCh:
		return
	default:
	}

	cache := m.getOrCreateCache(identity)

	// 已有检测任务正在执行，不重复提交。
	if cache.suspendedChecking {
		return
	}

	// 尚未到达检测周期。
	if !cache.lastSuspendedCheck.IsZero() &&
		now.Sub(cache.lastSuspendedCheck) < m.suspendedInterval {
		return
	}

	cache.suspendedChecking = true

	// 非阻塞提交，队列已满则等待下一轮重试。
	select {
	case m.taskQueue <- processStatusTask{
		identity:       identity,
		cache:          cache,
		checkSuspended: true,
	}:
		cache.lastSuspendedCheck = now

	default:
		cache.suspendedChecking = false
	}
}

// updateRespondingStatus 提交 GUI 窗口响应状态检测任务。
func (m *ProcessStatusMonitor) updateRespondingStatus(
	identity processIdentity,
	now time.Time,
) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 工作池已关闭，不再提交任务。
	select {
	case <-m.stopCh:
		return
	default:
	}

	cache := m.getOrCreateCache(identity)

	// 已有检测任务正在执行，不重复提交。
	if cache.respondingChecking {
		return
	}

	// 尚未到达检测周期。
	if !cache.lastRespondingCheck.IsZero() &&
		now.Sub(cache.lastRespondingCheck) < m.respondingInterval {
		return
	}

	cache.respondingChecking = true

	// 非阻塞提交，队列已满则等待下一轮重试。
	select {
	case m.taskQueue <- processStatusTask{
		identity:       identity,
		cache:          cache,
		checkSuspended: false,
	}:
		cache.lastRespondingCheck = now

	default:
		cache.respondingChecking = false
	}
}

// cleanupCache 清理已经退出的进程缓存。
func (m *ProcessStatusMonitor) cleanupCache(
	activeProcesses map[processIdentity]struct{},
) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for identity := range m.statusCache {
		if _, exists := activeProcesses[identity]; !exists {
			delete(m.statusCache, identity)
		}
	}
}

// Update 更新进程列表中的挂起状态和 GUI 响应状态。
func (m *ProcessStatusMonitor) Update(
	processInfos []model.ProcessInfo,
) {
	m.updateMu.Lock()
	defer m.updateMu.Unlock()

	// 工作池已经关闭，不再更新进程状态。
	select {
	case <-m.stopCh:
		return
	default:
	}

	now := time.Now()

	activeProcesses := make(map[processIdentity]struct{}, len(processInfos))
	processCount := len(processInfos)

	if processCount == 0 {
		m.nextProcessIndex = 0
		m.cleanupCache(activeProcesses)
		return
	}

	startIndex := m.nextProcessIndex % processCount

	for offset := 0; offset < processCount; offset++ {
		i := (startIndex + offset) % processCount
		processInfo := &processInfos[i]

		identity := processIdentity{
			PID:        processInfo.PID,
			CreateTime: processInfo.CreateTime,
		}

		activeProcesses[identity] = struct{}{}

		// 更新挂起状态。
		m.updateSuspendedStatus(identity, now)

		// 更新 GUI 响应状态。
		m.updateRespondingStatus(identity, now)

		// 将缓存状态写入当前进程信息。
		processInfo.IsSuspended, processInfo.IsResponding =
			m.GetProcessStatus(identity.PID, identity.CreateTime)

		// Windows 的进程状态检测以“是否整体挂起”为依据。
		// gopsutil 的 Windows Status 接口当前不受支持，因此不推断 sleeping 等状态。
		processInfo.Status = model.ProcessStatusUnknown
		if processInfo.IsSuspended != nil {
			if *processInfo.IsSuspended {
				processInfo.Status = model.ProcessStatusSuspended
			} else {
				processInfo.Status = model.ProcessStatusRunning
			}
		}
	}

	// 下一轮从不同位置开始，避免固定顺序造成任务饥饿。
	m.nextProcessIndex = (startIndex + 1) % processCount

	// 清理已经退出的进程缓存。
	m.cleanupCache(activeProcesses)
}

// worker 执行进程状态检测任务。
func (m *ProcessStatusMonitor) worker() {
	defer m.workerWG.Done()

	for {
		// 优先检查工作池是否已经关闭。
		select {
		case <-m.stopCh:
			return
		default:
		}

		select {
		case <-m.stopCh:
			return

		case task, ok := <-m.taskQueue:
			if !ok {
				return
			}

			// 在锁保护下确认任务是否允许开始执行。
			// Close 也会持有这把锁关闭 stopCh。
			// 因此任务与关闭操作具有明确的先后顺序。
			m.mu.Lock()

			select {
			case <-m.stopCh:
				m.mu.Unlock()

				// 关闭后取出的任务不再执行。
				// 恢复该任务对应的 checking 标志。
				m.clearTaskChecking(task)

				return

			default:
				// 此处确认任务已经进入执行阶段。
				m.mu.Unlock()
			}

			// 每个任务单独建立 panic 恢复边界。
			m.executeTaskSafely(task)
		}
	}
}

// executeTaskSafely 安全执行任务，防止单个任务的 panic 导致 Worker 退出。
func (m *ProcessStatusMonitor) executeTaskSafely(task processStatusTask) {
	defer func() {
		if recovered := recover(); recovered != nil {
			// 恢复任务对应的检测标志。
			m.clearTaskChecking(task)

			// 记录 panic 原因和堆栈，便于定位问题。
			log.Printf(
				"ProcessStatusMonitor 检测任务发生 panic: PID=%d, checkSuspended=%t, panic=%v\n%s",
				task.identity.PID,
				task.checkSuspended,
				recovered,
				debug.Stack(),
			)
		}
	}()

	m.executeTask(task)
}

// clearTaskChecking 清除发生异常的任务对应的检测标志。
// 只允许修改当前仍然有效的缓存实例。
func (m *ProcessStatusMonitor) clearTaskChecking(task processStatusTask) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cache := m.statusCache[task.identity]
	if cache == nil || cache != task.cache {
		return
	}

	if task.checkSuspended {
		cache.suspendedChecking = false
	} else {
		cache.respondingChecking = false
	}
}

// executeTask 执行单个进程状态检测任务。
func (m *ProcessStatusMonitor) executeTask(task processStatusTask) {
	// 确认任务对应的缓存实例仍然有效。
	m.mu.Lock()

	currentCache := m.statusCache[task.identity]
	if currentCache == nil || currentCache != task.cache {
		m.mu.Unlock()
		return
	}

	m.mu.Unlock()

	var (
		status *bool
		err    error
	)

	// 检测前验证 PID 对应的进程是否仍然是原进程。
	createTime, err := m.getProcessCreateTimeFn(task.identity.PID)
	if err != nil || createTime != task.identity.CreateTime {
		m.mu.Lock()

		if cache := m.statusCache[task.identity]; cache != nil && cache == task.cache {
			if task.checkSuspended {
				cache.suspendedChecking = false
			} else {
				cache.respondingChecking = false
			}
		}

		m.mu.Unlock()
		return
	}

	if task.checkSuspended {
		status, err = m.checkSuspendedStatusFn(task.identity.PID)
	} else {
		status, err = m.checkRespondingStatusFn(task.identity.PID)
	}

	// 检测结束后再次验证 PID 对应的进程身份。
	currentCreateTime, verifyErr := m.getProcessCreateTimeFn(task.identity.PID)
	if verifyErr != nil || currentCreateTime != task.identity.CreateTime {
		m.mu.Lock()

		if cache := m.statusCache[task.identity]; cache != nil && cache == task.cache {
			if task.checkSuspended {
				cache.suspendedChecking = false
			} else {
				cache.respondingChecking = false
			}
		}

		m.mu.Unlock()
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	cache := m.statusCache[task.identity]
	if cache == nil || cache != task.cache {
		return
	}

	if task.checkSuspended {
		cache.suspendedChecking = false

		if err == nil {
			cache.isSuspended = cloneBool(status)
		}
	} else {
		cache.respondingChecking = false

		if err == nil {
			cache.isResponding = cloneBool(status)
		}
	}
}

// Close 停止进程状态监控工作池。
func (m *ProcessStatusMonitor) Close() {
	m.closeOnce.Do(func() {
		// 等待正在执行的 Update() 完成。
		m.updateMu.Lock()
		defer m.updateMu.Unlock()

		m.mu.Lock()
		close(m.stopCh)
		m.mu.Unlock()
	})

	// 等待所有 Worker 退出。
	m.workerWG.Wait()
}
