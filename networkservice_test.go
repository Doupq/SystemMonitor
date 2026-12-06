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

type fakeNetworkMonitor struct {
	getFn   func() ([]model.NetworkInfo, error)
	closeFn func()

	mu         sync.Mutex
	closeCount int
}

func (m *fakeNetworkMonitor) GetNetworkInfo() ([]model.NetworkInfo, error) {
	if m.getFn != nil {
		return m.getFn()
	}
	return []model.NetworkInfo{}, nil
}

func (m *fakeNetworkMonitor) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.closeCount++
	if m.closeFn != nil {
		m.closeFn()
	}
}

func (m *fakeNetworkMonitor) getCloseCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.closeCount
}

func newTestNetworkService(fake *fakeNetworkMonitor) *NetworkService {
	return &NetworkService{
		newMonitorFn: func() (networkMonitor, error) {
			return fake, nil
		},
	}
}

func TestNetworkServiceGetBeforeStartup(t *testing.T) {
	service := NewNetworkService()
	if _, err := service.GetNetworkInfo(); err == nil {
		t.Fatal("服务启动前应该返回错误")
	}
}

func TestNetworkServiceStartupAndGet(t *testing.T) {
	expected := []model.NetworkInfo{
		{
			InterfaceName: "Ethernet",
			BytesSent:     1024,
			BytesRecv:     2048,
			SendRate:      100,
			ReceiveRate:   200,
			IsUp:          true,
		},
	}
	fake := &fakeNetworkMonitor{
		getFn: func() ([]model.NetworkInfo, error) {
			return expected, nil
		},
	}
	service := newTestNetworkService(fake)

	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("启动服务失败: %v", err)
	}

	results, err := service.GetNetworkInfo()
	if err != nil {
		t.Fatalf("获取网络信息失败: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("网络接口数量不正确，期望 1，实际 %d", len(results))
	}
	if results[0].InterfaceName != "Ethernet" ||
		results[0].BytesSent != 1024 ||
		results[0].BytesRecv != 2048 ||
		results[0].SendRate != 100 ||
		results[0].ReceiveRate != 200 ||
		!results[0].IsUp {
		t.Fatalf("网络接口数据不正确: %+v", results[0])
	}
}

func TestNetworkServiceStartupFailure(t *testing.T) {
	expectedErr := errors.New("test network initialization error")
	service := &NetworkService{
		newMonitorFn: func() (networkMonitor, error) {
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
	if _, err := service.GetNetworkInfo(); err == nil {
		t.Fatal("初始化失败后不应该允许获取网络信息")
	}
}

func TestNetworkServiceStartupFailureClosesMonitor(t *testing.T) {
	fake := &fakeNetworkMonitor{}
	expectedErr := errors.New("initialization failed")
	service := &NetworkService{
		newMonitorFn: func() (networkMonitor, error) {
			return fake, expectedErr
		},
	}

	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); !errors.Is(err, expectedErr) {
		t.Fatalf("启动错误 = %v，期望 %v", err, expectedErr)
	}
	if fake.getCloseCount() != 1 {
		t.Fatalf("初始化失败时应释放返回的监控器，关闭次数: %d", fake.getCloseCount())
	}
}

func TestNetworkServiceShutdown(t *testing.T) {
	fake := &fakeNetworkMonitor{}
	service := newTestNetworkService(fake)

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
	if _, err := service.GetNetworkInfo(); err == nil {
		t.Fatal("服务关闭后不应该允许获取网络信息")
	}
}

func TestNetworkServiceStartupTwice(t *testing.T) {
	fake := &fakeNetworkMonitor{}
	service := newTestNetworkService(fake)

	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("第一次启动失败: %v", err)
	}
	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err == nil {
		t.Fatal("重复启动应该返回错误")
	}
	if fake.getCloseCount() != 0 {
		t.Fatal("重复启动不应该关闭正在使用的监控器")
	}
	if err := service.ServiceShutdown(); err != nil {
		t.Fatalf("关闭服务失败: %v", err)
	}
}

func TestNetworkServiceShutdownWaitsForGet(t *testing.T) {
	getStarted := make(chan struct{})
	releaseGet := make(chan struct{})
	fake := &fakeNetworkMonitor{
		getFn: func() ([]model.NetworkInfo, error) {
			close(getStarted)
			<-releaseGet
			return []model.NetworkInfo{}, nil
		},
	}
	service := newTestNetworkService(fake)

	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("启动服务失败: %v", err)
	}

	getDone := make(chan struct{})
	go func() {
		defer close(getDone)
		_, _ = service.GetNetworkInfo()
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

func TestNetworkServiceNilReceiver(t *testing.T) {
	var service *NetworkService
	if _, err := service.GetNetworkInfo(); err == nil {
		t.Fatal("nil 网络服务应返回错误")
	}
	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err == nil {
		t.Fatal("nil 网络服务启动应返回错误")
	}
	if err := service.ServiceShutdown(); err != nil {
		t.Fatalf("nil 网络服务关闭不应报错: %v", err)
	}
}
