//go:build windows

package monitor

import (
	"testing"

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
