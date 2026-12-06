package main

import (
	"context"
	"fmt"
	"sync"

	"changeme/internal/model"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// networkMonitor 定义底层网络监控器需要提供的能力。
type networkMonitor interface {
	GetNetworkInfo() ([]model.NetworkInfo, error)
	Close()
}

// NetworkService 负责向 Wails 前端提供网络监控服务。
type NetworkService struct {
	mu sync.RWMutex

	monitor networkMonitor

	newMonitorFn func() (networkMonitor, error)

	started bool
	closed  bool
}

// NewNetworkService 创建网络监控服务。
func NewNetworkService() *NetworkService {
	return &NetworkService{
		newMonitorFn: newPlatformNetworkMonitor,
	}
}

// ServiceStartup 在 Wails 应用启动时初始化网络监控器。
func (s *NetworkService) ServiceStartup(
	ctx context.Context,
	options application.ServiceOptions,
) error {
	if s == nil {
		return fmt.Errorf("网络服务未初始化")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return fmt.Errorf("网络服务已经关闭")
	}
	if s.started {
		return fmt.Errorf("网络服务已经启动")
	}
	if s.newMonitorFn == nil {
		return fmt.Errorf("网络监控器创建函数未初始化")
	}

	monitor, err := s.newMonitorFn()
	if err != nil {
		if monitor != nil {
			monitor.Close()
		}
		return fmt.Errorf("初始化网络监控器失败: %w", err)
	}
	if monitor == nil {
		return fmt.Errorf("初始化网络监控器失败: 返回的监控器为空")
	}

	s.monitor = monitor
	s.started = true
	return nil
}

// GetNetworkInfo 获取当前系统的网络接口信息及实时传输速率。
func (s *NetworkService) GetNetworkInfo() ([]model.NetworkInfo, error) {
	if s == nil {
		return nil, fmt.Errorf("网络服务未初始化")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, fmt.Errorf("网络服务已经关闭")
	}
	if !s.started || s.monitor == nil {
		return nil, fmt.Errorf("网络服务尚未启动")
	}

	return s.monitor.GetNetworkInfo()
}

// ServiceShutdown 在 Wails 应用关闭时释放网络监控资源。
func (s *NetworkService) ServiceShutdown() error {
	if s == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	s.closed = true
	if s.monitor != nil {
		s.monitor.Close()
		s.monitor = nil
	}

	return nil
}
