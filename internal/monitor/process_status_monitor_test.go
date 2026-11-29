//go:build windows

package monitor

import (
	"testing"
	"time"

	"changeme/internal/model"
)

func TestProcessStatusMonitorUpdateRotation(t *testing.T) {
	processInfos := []model.ProcessInfo{
		{PID: 101, CreateTime: 1001},
		{PID: 202, CreateTime: 2002},
		{PID: 303, CreateTime: 3003},
	}

	m := &ProcessStatusMonitor{
		statusCache: make(map[processIdentity]*processStatusCache),
		taskQueue:   make(chan processStatusTask, 6),
		stopCh:      make(chan struct{}),
	}

	expectedOrders := [][]int32{
		{101, 202, 303},
		{202, 303, 101},
		{303, 101, 202},
	}

	for round, expectedOrder := range expectedOrders {
		m.Update(processInfos)

		for _, expectedPID := range expectedOrder {
			// 每个进程应该依次提交挂起状态和响应状态任务。
			for _, checkSuspended := range []bool{true, false} {
				select {
				case task := <-m.taskQueue:
					if task.identity.PID != expectedPID {
						t.Fatalf(
							"第 %d 轮任务顺序错误：期望 PID %d，实际 PID %d",
							round+1,
							expectedPID,
							task.identity.PID,
						)
					}

					if task.checkSuspended != checkSuspended {
						t.Fatalf(
							"PID %d 的任务类型错误：期望 checkSuspended=%v，实际为 %v",
							expectedPID,
							checkSuspended,
							task.checkSuspended,
						)
					}
				default:
					t.Fatalf("第 %d 轮任务队列提前为空", round+1)
				}
			}
		}

		if len(m.taskQueue) != 0 {
			t.Fatalf("第 %d 轮结束后仍有 %d 个未处理任务", round+1, len(m.taskQueue))
		}

		// 清空缓存，使下一轮可以重新提交检测任务。
		m.statusCache = make(map[processIdentity]*processStatusCache)
	}
}

func TestProcessStatusMonitorUpdateRotationReset(t *testing.T) {
	m := &ProcessStatusMonitor{
		statusCache:      make(map[processIdentity]*processStatusCache),
		taskQueue:        make(chan processStatusTask, 4),
		stopCh:           make(chan struct{}),
		nextProcessIndex: 2,
	}

	// 空进程列表应该将轮转索引重置为 0。
	m.Update(nil)

	if m.nextProcessIndex != 0 {
		t.Fatalf("空列表后轮转索引应为 0，实际为 %d", m.nextProcessIndex)
	}

	processInfos := []model.ProcessInfo{
		{PID: 101, CreateTime: 1001},
		{PID: 202, CreateTime: 2002},
	}

	m.Update(processInfos)

	// 重置后应该从第一个进程开始提交任务。
	for _, expectedPID := range []int32{101, 101, 202, 202} {
		select {
		case task := <-m.taskQueue:
			if task.identity.PID != expectedPID {
				t.Fatalf(
					"重置后任务顺序错误：期望 PID %d，实际 PID %d",
					expectedPID,
					task.identity.PID,
				)
			}
		default:
			t.Fatal("任务队列提前为空")
		}
	}

	if m.nextProcessIndex != 1 {
		t.Fatalf("第二轮更新后轮转索引应为 1，实际为 %d", m.nextProcessIndex)
	}
}

func TestProcessStatusMonitorQueueFull(t *testing.T) {
	identity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	m := &ProcessStatusMonitor{
		statusCache: make(map[processIdentity]*processStatusCache),
		taskQueue:   make(chan processStatusTask, 2),
		stopCh:      make(chan struct{}),
	}

	// 预先填满任务队列。
	m.taskQueue <- processStatusTask{
		identity: processIdentity{PID: 901},
	}
	m.taskQueue <- processStatusTask{
		identity: processIdentity{PID: 902},
	}

	processInfos := []model.ProcessInfo{
		{PID: identity.PID, CreateTime: identity.CreateTime},
	}

	// 队列满载时，Update 不应该阻塞。
	done := make(chan struct{})
	go func() {
		m.Update(processInfos)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("任务队列满载时，Update 发生阻塞")
	}

	// 队列应该仍然只有原来的两个任务。
	if len(m.taskQueue) != 2 {
		t.Fatalf("队列长度错误：期望 2，实际 %d", len(m.taskQueue))
	}

	cache := m.statusCache[identity]
	if cache == nil {
		t.Fatal("进程状态缓存未创建")
	}

	// 提交失败后，两个检测标志都应该恢复为 false。
	if cache.suspendedChecking {
		t.Fatal("挂起检测提交失败后，suspendedChecking 应恢复为 false")
	}

	if cache.respondingChecking {
		t.Fatal("响应检测提交失败后，respondingChecking 应恢复为 false")
	}

	if !cache.lastSuspendedCheck.IsZero() {
		t.Fatal("挂起检测提交失败后，不应该更新时间")
	}

	if !cache.lastRespondingCheck.IsZero() {
		t.Fatal("响应检测提交失败后，不应该更新时间")
	}

	// 清空原有任务队列。
	<-m.taskQueue
	<-m.taskQueue

	// 再次更新，此时应该能够成功提交两个检测任务。
	m.Update(processInfos)

	if len(m.taskQueue) != 2 {
		t.Fatalf("队列恢复空间后应提交 2 个任务，实际 %d 个", len(m.taskQueue))
	}

	if !cache.suspendedChecking {
		t.Fatal("重新提交后，suspendedChecking 应为 true")
	}

	if !cache.respondingChecking {
		t.Fatal("重新提交后，respondingChecking 应为 true")
	}

	if cache.lastSuspendedCheck.IsZero() {
		t.Fatal("重新提交后，应该更新挂起检测时间")
	}

	if cache.lastRespondingCheck.IsZero() {
		t.Fatal("重新提交后，应该更新响应检测时间")
	}
}

func TestProcessStatusMonitorCloseIdempotent(t *testing.T) {
	m := &ProcessStatusMonitor{
		statusCache: make(map[processIdentity]*processStatusCache),
		taskQueue:   make(chan processStatusTask, 4),
		stopCh:      make(chan struct{}),
	}

	// 第一次关闭。
	m.Close()

	// 第二次关闭不应该 panic 或阻塞。
	m.Close()

	// 关闭后调用 Update，不应该提交新的检测任务。
	processInfos := []model.ProcessInfo{
		{PID: 101, CreateTime: 1001},
	}

	m.Update(processInfos)

	if len(m.taskQueue) != 0 {
		t.Fatalf("关闭后不应该提交任务，实际队列长度为 %d", len(m.taskQueue))
	}

	if len(m.statusCache) != 0 {
		t.Fatalf("关闭后不应该创建进程缓存，实际缓存数量为 %d", len(m.statusCache))
	}

	// 确认停止信号已经关闭。
	select {
	case <-m.stopCh:
	default:
		t.Fatal("Close 执行后，stopCh 应该已经关闭")
	}
}

func TestProcessStatusMonitorCloseWaitsForUpdate(t *testing.T) {
	m := &ProcessStatusMonitor{
		statusCache: make(map[processIdentity]*processStatusCache),
		taskQueue:   make(chan processStatusTask, 4),
		stopCh:      make(chan struct{}),
	}

	processInfos := []model.ProcessInfo{
		{PID: 101, CreateTime: 1001},
	}

	// 持有 mu，使 Update 在状态更新阶段阻塞。
	m.mu.Lock()

	updateDone := make(chan struct{})
	go func() {
		m.Update(processInfos)
		close(updateDone)
	}()

	// 等待 Update 获取 updateMu。
	deadline := time.After(time.Second)
	for {
		if !m.updateMu.TryLock() {
			break
		}
		m.updateMu.Unlock()

		select {
		case <-deadline:
			m.mu.Unlock()
			t.Fatal("等待 Update 获取 updateMu 超时")
		default:
			time.Sleep(time.Millisecond)
		}
	}

	closeDone := make(chan struct{})
	go func() {
		m.Close()
		close(closeDone)
	}()

	// Close 不应该在 Update 完成前返回。
	select {
	case <-closeDone:
		m.mu.Unlock()
		t.Fatal("Update 尚未完成，Close 不应该提前返回")
	case <-time.After(50 * time.Millisecond):
	}

	// 释放 mu，让 Update 继续执行。
	m.mu.Unlock()

	select {
	case <-updateDone:
	case <-time.After(time.Second):
		t.Fatal("Update 未能正常完成")
	}

	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("Update 完成后，Close 未能正常返回")
	}
}

func TestProcessStatusMonitorCloseWaitsForWorkers(t *testing.T) {
	m := &ProcessStatusMonitor{
		statusCache: make(map[processIdentity]*processStatusCache),
		taskQueue:   make(chan processStatusTask, 4),
		stopCh:      make(chan struct{}),
	}

	const workerCount = 2

	workerExited := make(chan struct{}, workerCount)

	for i := 0; i < workerCount; i++ {
		m.workerWG.Add(1)

		go func() {
			m.worker()
			workerExited <- struct{}{}
		}()
	}

	// 关闭监控器，并等待所有 Worker 退出。
	m.Close()

	// 验证两个 Worker 都已经退出。
	for i := 0; i < workerCount; i++ {
		select {
		case <-workerExited:
		case <-time.After(time.Second):
			t.Fatalf("等待第 %d 个 Worker 退出超时", i+1)
		}
	}

	// 再次关闭，验证重复关闭仍然安全。
	m.Close()
}
