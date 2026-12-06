package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"changeme/internal/model"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type fakeProcessMonitor struct {
	getFn   func() ([]model.ProcessInfo, error)
	closeFn func()

	closeMu    sync.Mutex
	closeCount int
}

func (m *fakeProcessMonitor) GetProcessInfo() ([]model.ProcessInfo, error) {
	if m.getFn != nil {
		return m.getFn()
	}

	return []model.ProcessInfo{}, nil
}

func (m *fakeProcessMonitor) Close() {
	m.closeMu.Lock()
	defer m.closeMu.Unlock()

	m.closeCount++

	if m.closeFn != nil {
		m.closeFn()
	}
}

func (m *fakeProcessMonitor) getCloseCount() int {
	m.closeMu.Lock()
	defer m.closeMu.Unlock()

	return m.closeCount
}

func newTestProcessService(
	fake *fakeProcessMonitor,
) *ProcessService {
	return &ProcessService{
		newMonitorFn: func() (processMonitor, error) {
			return fake, nil
		},
	}
}

// TestProcessServiceGetBeforeStartup 验证启动前不能获取进程信息。
func TestProcessServiceGetBeforeStartup(t *testing.T) {
	service := NewProcessService()

	_, err := service.GetProcessInfo()
	if err == nil {
		t.Fatal("服务启动前应该返回错误")
	}
}

// TestProcessServiceStartup 验证服务启动和数据获取。
func TestProcessServiceStartup(t *testing.T) {
	expected := []model.ProcessInfo{
		{
			PID:  1234,
			Name: "test.exe",
		},
	}

	fake := &fakeProcessMonitor{
		getFn: func() ([]model.ProcessInfo, error) {
			return expected, nil
		},
	}

	service := newTestProcessService(fake)

	err := service.ServiceStartup(context.Background(), application.ServiceOptions{})
	if err != nil {
		t.Fatalf("启动服务失败: %v", err)
	}

	results, err := service.GetProcessInfo()
	if err != nil {
		t.Fatalf("获取进程信息失败: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("进程数量不正确，期望 1，实际 %d", len(results))
	}

	if results[0].PID != 1234 {
		t.Fatalf("PID 不正确，期望 1234，实际 %d", results[0].PID)
	}

	if results[0].Name != "test.exe" {
		t.Fatalf("进程名称不正确，实际 %s", results[0].Name)
	}
}

// TestProcessServiceStartupFailure 验证监控器初始化失败。
func TestProcessServiceStartupFailure(t *testing.T) {
	expectedErr := errors.New("test initialization error")

	service := &ProcessService{
		newMonitorFn: func() (processMonitor, error) {
			return nil, expectedErr
		},
	}

	err := service.ServiceStartup(context.Background(), application.ServiceOptions{})
	if err == nil {
		t.Fatal("初始化失败时应该返回错误")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("返回错误没有保留原始错误: %v", err)
	}

	_, err = service.GetProcessInfo()
	if err == nil {
		t.Fatal("初始化失败后不应该允许获取进程信息")
	}
}

// TestProcessServiceShutdown 验证关闭服务时释放监控器。
func TestProcessServiceShutdown(t *testing.T) {
	fake := &fakeProcessMonitor{}
	service := newTestProcessService(fake)

	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("启动服务失败: %v", err)
	}

	if err := service.ServiceShutdown(); err != nil {
		t.Fatalf("关闭服务失败: %v", err)
	}

	if fake.getCloseCount() != 1 {
		t.Fatalf("监控器关闭次数不正确，实际 %d", fake.getCloseCount())
	}

	if err := service.ServiceShutdown(); err != nil {
		t.Fatalf("重复关闭服务失败: %v", err)
	}

	if fake.getCloseCount() != 1 {
		t.Fatalf("重复关闭导致监控器被多次关闭，实际 %d", fake.getCloseCount())
	}

	_, err := service.GetProcessInfo()
	if err == nil {
		t.Fatal("服务关闭后不应该允许获取进程信息")
	}
}

// TestProcessServiceStartupTwice 验证重复启动会返回错误。
func TestProcessServiceStartupTwice(t *testing.T) {
	fake := &fakeProcessMonitor{}
	service := newTestProcessService(fake)

	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("第一次启动失败: %v", err)
	}

	err := service.ServiceStartup(context.Background(), application.ServiceOptions{})
	if err == nil {
		t.Fatal("重复启动应该返回错误")
	}

	if fake.getCloseCount() != 0 {
		t.Fatal("重复启动不应该关闭正在使用的监控器")
	}

	if err := service.ServiceShutdown(); err != nil {
		t.Fatalf("关闭服务失败: %v", err)
	}
}

// TestProcessServiceShutdownWaitsForGet 验证关闭会等待正在执行的数据采集。
func TestProcessServiceShutdownWaitsForGet(t *testing.T) {
	getStarted := make(chan struct{})
	releaseGet := make(chan struct{})

	fake := &fakeProcessMonitor{
		getFn: func() ([]model.ProcessInfo, error) {
			close(getStarted)
			<-releaseGet
			return []model.ProcessInfo{}, nil
		},
	}

	service := newTestProcessService(fake)

	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("启动服务失败: %v", err)
	}

	getDone := make(chan struct{})

	go func() {
		defer close(getDone)
		_, _ = service.GetProcessInfo()
	}()

	select {
	case <-getStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("采集操作未能正常开始")
	}

	shutdownDone := make(chan struct{})

	go func() {
		defer close(shutdownDone)
		_ = service.ServiceShutdown()
	}()

	select {
	case <-shutdownDone:
		t.Fatal("采集尚未结束，服务不应该提前关闭")
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseGet)

	select {
	case <-getDone:
	case <-time.After(5 * time.Second):
		t.Fatal("采集操作未能正常结束")
	}

	select {
	case <-shutdownDone:
	case <-time.After(5 * time.Second):
		t.Fatal("服务关闭未能正常完成")
	}

	if fake.getCloseCount() != 1 {
		t.Fatalf("监控器关闭次数不正确，实际 %d", fake.getCloseCount())
	}
}
