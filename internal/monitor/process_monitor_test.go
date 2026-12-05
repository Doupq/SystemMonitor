//go:build windows

package monitor

import (
	"sync"
	"testing"
	"time"
)

// TestProcessMonitor 验证进程监控器的连续采样功能。
func TestProcessMonitor(t *testing.T) {
	monitor, err := NewProcessMonitor()
	if err != nil {
		t.Fatalf("创建进程监控器失败: %v", err)
	}
	defer monitor.Close()

	// 第一次采样。
	firstResults, err := monitor.GetProcessInfo()
	if err != nil {
		t.Fatalf("第一次获取进程信息失败: %v", err)
	}

	if len(firstResults) == 0 {
		t.Fatal("第一次采样没有获取到进程")
	}

	t.Logf("第一次采样获取到 %d 个进程", len(firstResults))

	// 首次采样应建立快照，CPU 使用率为 0。
	for _, process := range firstResults {
		if process.CPUPercent != 0 {
			t.Errorf(
				"首次采样的进程 CPU 使用率应为 0，PID: %d，实际: %.2f%%",
				process.PID,
				process.CPUPercent,
			)
		}
	}

	// 等待约 1 秒，再进行第二次采样。
	time.Sleep(time.Second)

	secondResults, err := monitor.GetProcessInfo()
	if err != nil {
		t.Fatalf("第二次获取进程信息失败: %v", err)
	}

	if len(secondResults) == 0 {
		t.Fatal("第二次采样没有获取到进程")
	}

	t.Logf("第二次采样获取到 %d 个进程", len(secondResults))

	// 检查 CPU 使用率范围。
	for _, process := range secondResults {
		if process.CPUPercent < 0 || process.CPUPercent > 100 {
			t.Errorf(
				"进程 CPU 使用率超出范围，PID: %d，使用率: %.2f%%",
				process.PID,
				process.CPUPercent,
			)
		}

		if process.MemoryPercent < 0 || process.MemoryPercent > 100 {
			t.Errorf(
				"进程内存百分比超出范围，PID: %d，使用率: %.4f%%",
				process.PID,
				process.MemoryPercent,
			)
		}
	}

	// 输出前 10 个进程的采样结果。
	for i, process := range secondResults {
		if i >= 10 {
			break
		}

		t.Logf(
			"PID: %d，进程: %s，CPU: %.2f%%，内存: %.2f MB，内存占比: %.4f%%",
			process.PID,
			process.Name,
			process.CPUPercent,
			float64(process.MemoryBytes)/(1024*1024),
			process.MemoryPercent,
		)
	}
}

// TestProcessMonitorCloseIdempotent 验证重复关闭的安全性。
func TestProcessMonitorCloseIdempotent(t *testing.T) {
	monitor, err := NewProcessMonitor()
	if err != nil {
		t.Fatalf("创建进程监控器失败: %v", err)
	}

	monitor.Close()
	monitor.Close()
	monitor.Close()

	monitor.mu.RLock()
	closed := monitor.closed
	monitor.mu.RUnlock()

	if !closed {
		t.Fatal("Close 执行后，closed 应为 true")
	}
}

// TestProcessMonitorGetProcessInfoAfterClose 验证关闭后拒绝采集。
func TestProcessMonitorGetProcessInfoAfterClose(t *testing.T) {
	monitor, err := NewProcessMonitor()
	if err != nil {
		t.Fatalf("创建进程监控器失败: %v", err)
	}

	monitor.Close()

	_, err = monitor.GetProcessInfo()
	if err == nil {
		t.Fatal("监控器关闭后，GetProcessInfo 应返回错误")
	}

	const expectedError = "进程监控器已经关闭"

	if err.Error() != expectedError {
		t.Fatalf(
			"关闭后的错误信息不正确：期望 %q，实际 %q",
			expectedError,
			err.Error(),
		)
	}
}

// TestProcessMonitorConcurrentGetAndClose 验证采集与关闭并发执行的安全性。
func TestProcessMonitorConcurrentGetAndClose(t *testing.T) {
	monitor, err := NewProcessMonitor()
	if err != nil {
		t.Fatalf("创建进程监控器失败: %v", err)
	}

	const workerCount = 8

	start := make(chan struct{})
	var workerWG sync.WaitGroup

	workerWG.Add(workerCount)

	for i := 0; i < workerCount; i++ {
		go func(workerID int) {
			defer workerWG.Done()

			<-start

			for j := 0; j < 5; j++ {
				_, err := monitor.GetProcessInfo()
				if err != nil {
					// 关闭发生后，采集返回错误是预期行为。
					return
				}
			}
		}(i)
	}

	// 同时启动所有采集 Goroutine。
	close(start)

	// 与采集操作并发执行关闭。
	closeDone := make(chan struct{})

	go func() {
		monitor.Close()
		close(closeDone)
	}()

	select {
	case <-closeDone:
	case <-time.After(15 * time.Second):
		t.Fatal("并发采集期间，Close 未能正常返回")
	}

	// 等待所有采集 Goroutine 退出。
	workersDone := make(chan struct{})

	go func() {
		workerWG.Wait()
		close(workersDone)
	}()

	select {
	case <-workersDone:
	case <-time.After(15 * time.Second):
		t.Fatal("并发采集 Goroutine 未能正常退出")
	}

	// 验证关闭后不能继续采集。
	_, err = monitor.GetProcessInfo()
	if err == nil {
		t.Fatal("关闭后不应该允许新的采集操作")
	}

	// 再次关闭，验证幂等性。
	monitor.Close()
}

// TestProcessMonitorConcurrentClose 验证多个 Goroutine 同时关闭的安全性。
func TestProcessMonitorConcurrentClose(t *testing.T) {
	monitor, err := NewProcessMonitor()
	if err != nil {
		t.Fatalf("创建进程监控器失败: %v", err)
	}

	const closeCount = 10

	start := make(chan struct{})
	var closeWG sync.WaitGroup

	closeWG.Add(closeCount)

	for i := 0; i < closeCount; i++ {
		go func() {
			defer closeWG.Done()

			<-start
			monitor.Close()
		}()
	}

	// 同时触发所有 Close 调用。
	close(start)

	done := make(chan struct{})

	go func() {
		closeWG.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("多个 Goroutine 并发调用 Close 时发生阻塞")
	}

	monitor.mu.RLock()
	closed := monitor.closed
	monitor.mu.RUnlock()

	if !closed {
		t.Fatal("并发关闭完成后，closed 应为 true")
	}

	// 验证关闭后的采集请求被拒绝。
	_, err = monitor.GetProcessInfo()
	if err == nil {
		t.Fatal("关闭后不应该允许新的采集操作")
	}
}
