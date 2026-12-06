//go:build windows

package monitor

import (
	"fmt"
	"sync"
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

	m.Update(nil)

	if m.nextProcessIndex != 0 {
		t.Fatalf("空列表后轮转索引应为 0，实际为 %d", m.nextProcessIndex)
	}

	processInfos := []model.ProcessInfo{
		{PID: 101, CreateTime: 1001},
		{PID: 202, CreateTime: 2002},
	}

	m.Update(processInfos)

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

	m.taskQueue <- processStatusTask{
		identity: processIdentity{PID: 901},
	}
	m.taskQueue <- processStatusTask{
		identity: processIdentity{PID: 902},
	}

	processInfos := []model.ProcessInfo{
		{PID: identity.PID, CreateTime: identity.CreateTime},
	}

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

	if len(m.taskQueue) != 2 {
		t.Fatalf("队列长度错误：期望 2，实际 %d", len(m.taskQueue))
	}

	cache := m.statusCache[identity]
	if cache == nil {
		t.Fatal("进程状态缓存未创建")
	}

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

	<-m.taskQueue
	<-m.taskQueue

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

	m.Close()
	m.Close()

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

	m.mu.Lock()

	updateDone := make(chan struct{})
	go func() {
		m.Update(processInfos)
		close(updateDone)
	}()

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

	select {
	case <-closeDone:
		m.mu.Unlock()
		t.Fatal("Update 尚未完成，Close 不应该提前返回")
	case <-time.After(50 * time.Millisecond):
	}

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

	m.Close()

	for i := 0; i < workerCount; i++ {
		select {
		case <-workerExited:
		case <-time.After(time.Second):
			t.Fatalf("等待第 %d 个 Worker 退出超时", i+1)
		}
	}

	m.Close()
}

func TestProcessStatusMonitorCloseWaitsForRunningTask(t *testing.T) {
	identity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	cache := &processStatusCache{
		suspendedChecking: true,
	}

	taskStarted := make(chan struct{})
	releaseTask := make(chan struct{})
	closeDone := make(chan struct{})

	var releaseOnce sync.Once
	release := func() {
		releaseOnce.Do(func() {
			close(releaseTask)
		})
	}
	defer release()

	result := true

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			identity: cache,
		},
		taskQueue: make(chan processStatusTask, 4),
		stopCh:    make(chan struct{}),

		getProcessCreateTimeFn: func(pid int32) (int64, error) {
			return identity.CreateTime, nil
		},

		checkSuspendedStatusFn: func(pid int32) (*bool, error) {
			close(taskStarted)
			<-releaseTask
			return &result, nil
		},
	}

	m.workerWG.Add(1)
	go m.worker()

	m.taskQueue <- processStatusTask{
		identity:       identity,
		cache:          cache,
		checkSuspended: true,
	}

	select {
	case <-taskStarted:
	case <-time.After(time.Second):
		t.Fatal("等待检测任务启动超时")
	}

	go func() {
		m.Close()
		close(closeDone)
	}()

	select {
	case <-closeDone:
		t.Fatal("检测任务仍在执行时，Close 不应该提前返回")
	case <-time.After(50 * time.Millisecond):
	}

	release()

	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("检测任务完成后，Close 未能正常返回")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if cache.suspendedChecking {
		t.Fatal("任务完成后，suspendedChecking 应为 false")
	}

	if cache.isSuspended == nil || !*cache.isSuspended {
		t.Fatal("任务完成后，挂起状态没有正确更新")
	}
}

func TestProcessStatusMonitorWorkerDoesNotExecuteTaskAfterClose(t *testing.T) {
	identity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	cache := &processStatusCache{
		suspendedChecking: true,
	}

	taskExecuted := make(chan struct{})

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			identity: cache,
		},
		taskQueue: make(chan processStatusTask, 4),
		stopCh:    make(chan struct{}),

		getProcessCreateTimeFn: func(pid int32) (int64, error) {
			return identity.CreateTime, nil
		},

		checkSuspendedStatusFn: func(pid int32) (*bool, error) {
			close(taskExecuted)

			result := true
			return &result, nil
		},
	}

	workerExited := make(chan struct{})

	m.workerWG.Add(1)
	go func() {
		m.worker()
		close(workerExited)
	}()

	m.Close()

	select {
	case <-workerExited:
	case <-time.After(time.Second):
		t.Fatal("Close 返回后，Worker 应该已经退出")
	}

	// Worker 已退出，此时再提交任务不应该触发检测函数。
	m.taskQueue <- processStatusTask{
		identity:       identity,
		cache:          cache,
		checkSuspended: true,
	}

	select {
	case <-taskExecuted:
		t.Fatal("Close 返回后，不应该再执行新的检测任务")
	case <-time.After(50 * time.Millisecond):
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if !cache.suspendedChecking {
		t.Fatal("未执行的任务不应该修改其检测标志")
	}
}

func TestProcessStatusMonitorExecuteTaskIgnoresStaleCache(t *testing.T) {
	identity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	oldSuspended := true
	oldResponding := false

	oldCache := &processStatusCache{
		isSuspended:       &oldSuspended,
		isResponding:      &oldResponding,
		suspendedChecking: true,
	}

	newSuspended := false
	newResponding := true

	newCache := &processStatusCache{
		isSuspended:        &newSuspended,
		isResponding:       &newResponding,
		suspendedChecking:  true,
		respondingChecking: true,
	}

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			identity: newCache,
		},
		taskQueue: make(chan processStatusTask, 4),
		stopCh:    make(chan struct{}),
	}

	task := processStatusTask{
		identity:       identity,
		cache:          oldCache,
		checkSuspended: true,
	}

	m.executeTask(task)

	if newCache.isSuspended == nil || *newCache.isSuspended != newSuspended {
		t.Fatal("旧任务不应该修改新缓存的挂起状态")
	}

	if newCache.isResponding == nil || *newCache.isResponding != newResponding {
		t.Fatal("旧任务不应该修改新缓存的响应状态")
	}

	if !newCache.suspendedChecking {
		t.Fatal("旧任务不应该清除新缓存的挂起检测标志")
	}

	if !newCache.respondingChecking {
		t.Fatal("旧任务不应该清除新缓存的响应检测标志")
	}

	if oldCache.isSuspended == nil || *oldCache.isSuspended != oldSuspended {
		t.Fatal("旧任务不应该修改原缓存的挂起状态")
	}

	if oldCache.isResponding == nil || *oldCache.isResponding != oldResponding {
		t.Fatal("旧任务不应该修改原缓存的响应状态")
	}
}

func TestProcessStatusMonitorExecuteTaskIgnoresCacheReplacedDuringCheck(t *testing.T) {
	identity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	oldSuspended := true
	oldResponding := false

	oldCache := &processStatusCache{
		isSuspended:       &oldSuspended,
		isResponding:      &oldResponding,
		suspendedChecking: true,
	}

	newSuspended := false
	newResponding := true

	newCache := &processStatusCache{
		isSuspended:        &newSuspended,
		isResponding:       &newResponding,
		suspendedChecking:  true,
		respondingChecking: true,
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})

	var releaseOnce sync.Once
	releaseCheck := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}
	defer releaseCheck()

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			identity: oldCache,
		},
		taskQueue: make(chan processStatusTask, 4),
		stopCh:    make(chan struct{}),

		getProcessCreateTimeFn: func(pid int32) (int64, error) {
			return identity.CreateTime, nil
		},
		checkSuspendedStatusFn: func(pid int32) (*bool, error) {
			close(entered)
			<-release

			result := false
			return &result, nil
		},
	}

	task := processStatusTask{
		identity:       identity,
		cache:          oldCache,
		checkSuspended: true,
	}

	go func() {
		m.executeTask(task)
		close(done)
	}()

	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("等待检测函数启动超时")
	}

	m.mu.Lock()
	m.statusCache[identity] = newCache
	m.mu.Unlock()

	releaseCheck()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("等待旧任务执行结束超时")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if newCache.isSuspended == nil || *newCache.isSuspended != newSuspended {
		t.Fatal("旧任务不应该修改新缓存的挂起状态")
	}

	if newCache.isResponding == nil || *newCache.isResponding != newResponding {
		t.Fatal("旧任务不应该修改新缓存的响应状态")
	}

	if !newCache.suspendedChecking {
		t.Fatal("旧任务不应该清除新缓存的挂起检测标志")
	}

	if !newCache.respondingChecking {
		t.Fatal("旧任务不应该清除新缓存的响应检测标志")
	}

	if oldCache.isSuspended == nil || *oldCache.isSuspended != oldSuspended {
		t.Fatal("旧任务不应该修改原缓存的挂起状态")
	}

	if oldCache.isResponding == nil || *oldCache.isResponding != oldResponding {
		t.Fatal("旧任务不应该修改原缓存的响应状态")
	}
}

func TestProcessStatusMonitorExecuteTaskDoesNotClearNewCacheOnIdentityMismatch(t *testing.T) {
	identity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	oldCache := &processStatusCache{
		suspendedChecking: true,
	}

	newCache := &processStatusCache{
		suspendedChecking:  true,
		respondingChecking: true,
	}

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			identity: oldCache,
		},
		taskQueue: make(chan processStatusTask, 4),
		stopCh:    make(chan struct{}),
	}

	m.getProcessCreateTimeFn = func(pid int32) (int64, error) {
		m.mu.Lock()
		m.statusCache[identity] = newCache
		m.mu.Unlock()

		return identity.CreateTime + 1, nil
	}

	task := processStatusTask{
		identity:       identity,
		cache:          oldCache,
		checkSuspended: true,
	}

	m.executeTask(task)

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.statusCache[identity] != newCache {
		t.Fatal("缓存不应该被旧任务替换")
	}

	if !newCache.suspendedChecking {
		t.Fatal("旧任务不应该清除新缓存的挂起检测标志")
	}

	if !newCache.respondingChecking {
		t.Fatal("旧任务不应该清除新缓存的响应检测标志")
	}

	if !oldCache.suspendedChecking {
		t.Fatal("旧任务不应该修改旧缓存的检测标志")
	}
}

func TestProcessStatusMonitorWorkerClearsCheckingAfterPanic(t *testing.T) {
	identity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	cache := &processStatusCache{
		suspendedChecking:  true,
		respondingChecking: true,
	}

	panicStarted := make(chan struct{})

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			identity: cache,
		},
		taskQueue: make(chan processStatusTask, 4),
		stopCh:    make(chan struct{}),

		getProcessCreateTimeFn: func(pid int32) (int64, error) {
			return identity.CreateTime, nil
		},

		checkSuspendedStatusFn: func(pid int32) (*bool, error) {
			close(panicStarted)
			panic("模拟挂起状态检测 panic")
		},
	}

	m.workerWG.Add(1)
	go m.worker()
	defer m.Close()

	m.taskQueue <- processStatusTask{
		identity:       identity,
		cache:          cache,
		checkSuspended: true,
	}

	select {
	case <-panicStarted:
	case <-time.After(time.Second):
		t.Fatal("等待检测函数触发 panic 超时")
	}

	// 等待 Worker 捕获 panic 并清除检测标志。
	deadline := time.Now().Add(time.Second)

	for {
		m.mu.Lock()
		suspendedChecking := cache.suspendedChecking
		respondingChecking := cache.respondingChecking
		m.mu.Unlock()

		if !suspendedChecking {
			if !respondingChecking {
				t.Fatal("panic 不应该清除响应检测标志")
			}
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("panic 后 suspendedChecking 未恢复为 false")
		}

		time.Sleep(time.Millisecond)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if cache.isSuspended != nil {
		t.Fatal("检测发生 panic 时，不应该更新挂起状态")
	}

	if cache.isResponding != nil {
		t.Fatal("检测发生 panic 时，不应该更新响应状态")
	}
}

func TestProcessStatusMonitorWorkerContinuesAfterPanic(t *testing.T) {
	firstIdentity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	secondIdentity := processIdentity{
		PID:        202,
		CreateTime: 2002,
	}

	firstCache := &processStatusCache{
		suspendedChecking: true,
	}

	secondCache := &processStatusCache{
		respondingChecking: true,
	}

	secondCheckStarted := make(chan struct{})

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			firstIdentity:  firstCache,
			secondIdentity: secondCache,
		},
		taskQueue: make(chan processStatusTask, 4),
		stopCh:    make(chan struct{}),

		getProcessCreateTimeFn: func(pid int32) (int64, error) {
			switch pid {
			case firstIdentity.PID:
				return firstIdentity.CreateTime, nil
			case secondIdentity.PID:
				return secondIdentity.CreateTime, nil
			default:
				return 0, fmt.Errorf("未知 PID: %d", pid)
			}
		},

		checkSuspendedStatusFn: func(pid int32) (*bool, error) {
			panic("模拟第一个任务发生 panic")
		},

		checkRespondingStatusFn: func(pid int32) (*bool, error) {
			close(secondCheckStarted)

			result := true
			return &result, nil
		},
	}

	m.workerWG.Add(1)
	go m.worker()
	defer m.Close()

	// 按顺序提交两个任务。
	m.taskQueue <- processStatusTask{
		identity:       firstIdentity,
		cache:          firstCache,
		checkSuspended: true,
	}

	m.taskQueue <- processStatusTask{
		identity:       secondIdentity,
		cache:          secondCache,
		checkSuspended: false,
	}

	// 第一个任务发生 panic 后，Worker 应继续执行第二个任务。
	select {
	case <-secondCheckStarted:
	case <-time.After(time.Second):
		t.Fatal("第一个任务发生 panic 后，Worker 没有继续执行第二个任务")
	}

	// 等待第二个任务完成缓存更新。
	deadline := time.Now().Add(time.Second)

	for {
		m.mu.Lock()

		responding := cloneBool(secondCache.isResponding)
		respondingChecking := secondCache.respondingChecking

		m.mu.Unlock()

		if responding != nil && *responding {
			if respondingChecking {
				t.Fatal("第二个任务完成后，respondingChecking 应为 false")
			}
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("Worker 没有成功完成第二个任务")
		}

		time.Sleep(time.Millisecond)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if firstCache.suspendedChecking {
		t.Fatal("第一个任务 panic 后，suspendedChecking 应为 false")
	}

	if secondCache.isResponding == nil || !*secondCache.isResponding {
		t.Fatal("第二个任务的响应状态没有正确更新")
	}
}

func TestProcessStatusMonitorWorkerPanicDoesNotClearReplacedCache(t *testing.T) {
	identity := processIdentity{
		PID:        101,
		CreateTime: 1001,
	}

	oldCache := &processStatusCache{
		suspendedChecking: true,
	}

	newCache := &processStatusCache{
		suspendedChecking:  true,
		respondingChecking: true,
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	secondCheckStarted := make(chan struct{})

	var releaseOnce sync.Once
	releaseCheck := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			identity: oldCache,
		},
		taskQueue: make(chan processStatusTask, 4),
		stopCh:    make(chan struct{}),

		getProcessCreateTimeFn: func(pid int32) (int64, error) {
			return identity.CreateTime, nil
		},

		checkSuspendedStatusFn: func(pid int32) (*bool, error) {
			close(entered)
			<-release

			panic("模拟缓存替换期间发生 panic")
		},

		checkRespondingStatusFn: func(pid int32) (*bool, error) {
			close(secondCheckStarted)

			result := true
			return &result, nil
		},
	}

	m.workerWG.Add(1)
	go m.worker()
	defer m.Close()
	defer releaseCheck()

	// 提交旧缓存对应的任务。
	m.taskQueue <- processStatusTask{
		identity:       identity,
		cache:          oldCache,
		checkSuspended: true,
	}

	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("等待第一个检测任务启动超时")
	}

	// 在旧任务检测过程中替换缓存。
	m.mu.Lock()
	m.statusCache[identity] = newCache
	m.mu.Unlock()

	// 提交新缓存对应的第二个任务。
	m.taskQueue <- processStatusTask{
		identity:       identity,
		cache:          newCache,
		checkSuspended: false,
	}

	// 释放旧任务，使其发生 panic。
	releaseCheck()

	// 确认同一个 Worker 继续执行了新任务。
	select {
	case <-secondCheckStarted:
	case <-time.After(time.Second):
		t.Fatal("旧任务 panic 后，Worker 没有继续执行新任务")
	}

	// 等待新任务完成。
	deadline := time.Now().Add(time.Second)

	for {
		m.mu.Lock()

		responding := cloneBool(newCache.isResponding)
		respondingChecking := newCache.respondingChecking

		m.mu.Unlock()

		if responding != nil && *responding {
			if respondingChecking {
				t.Fatal("新任务完成后，响应检测标志没有清除")
			}
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("新任务没有成功更新缓存")
		}

		time.Sleep(time.Millisecond)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.statusCache[identity] != newCache {
		t.Fatal("旧任务 panic 不应该替换新缓存")
	}

	if !newCache.suspendedChecking {
		t.Fatal("旧任务 panic 不应该清除新缓存的挂起检测标志")
	}

	if newCache.isSuspended != nil {
		t.Fatal("旧任务 panic 不应该修改新缓存的挂起状态")
	}
}


// TestProcessStatusMonitorUpdateMapsSuspendedStateToStatus verifies that the
// public process status follows the cached Windows suspension result.
func TestProcessStatusMonitorUpdateMapsSuspendedStateToStatus(t *testing.T) {
	suspended := true
	notSuspended := false

	processInfos := []model.ProcessInfo{
		{PID: 101, CreateTime: 1001},
		{PID: 202, CreateTime: 2002},
		{PID: 303, CreateTime: 3003},
	}

	m := &ProcessStatusMonitor{
		statusCache: map[processIdentity]*processStatusCache{
			{PID: 101, CreateTime: 1001}: {isSuspended: &suspended},
			{PID: 202, CreateTime: 2002}: {isSuspended: &notSuspended},
			{PID: 303, CreateTime: 3003}: {},
		},
		taskQueue:          make(chan processStatusTask, 6),
		stopCh:             make(chan struct{}),
		suspendedInterval:  time.Hour,
		respondingInterval: time.Hour,
	}

	m.Update(processInfos)

	expected := []string{
		model.ProcessStatusSuspended,
		model.ProcessStatusRunning,
		model.ProcessStatusUnknown,
	}

	for i, want := range expected {
		if processInfos[i].Status != want {
			t.Errorf(
				"PID %d 状态映射错误：期望 %q，实际 %q",
				processInfos[i].PID,
				want,
				processInfos[i].Status,
			)
		}
	}
}
