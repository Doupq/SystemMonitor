package main

import (
	"context"
	"fmt"
	"sync"

	"changeme/internal/model"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// processMonitor 定义底层进程监控器需要提供的能力。
type processMonitor interface {
	GetProcessInfo() ([]model.ProcessInfo, error)
	Close()
}

// ProcessService 负责向 Wails 前端提供进程监控服务。
type ProcessService struct {
	mu sync.RWMutex

	monitor processMonitor

	newMonitorFn func() (processMonitor, error)

	started bool
	closed  bool
}

// NewProcessService 创建进程监控服务。
func NewProcessService() *ProcessService {
	return &ProcessService{
		newMonitorFn: newPlatformProcessMonitor,
	}
}

// ServiceStartup 在 Wails 应用启动时初始化进程监控器。
func (s *ProcessService) ServiceStartup(
	ctx context.Context,
	options application.ServiceOptions,
) error {
	if s == nil {
		return fmt.Errorf("进程服务未初始化")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return fmt.Errorf("进程服务已经关闭")
	}

	if s.started {
		return fmt.Errorf("进程服务已经启动")
	}

	if s.newMonitorFn == nil {
		return fmt.Errorf("进程监控器创建函数未初始化")
	}

	monitor, err := s.newMonitorFn()
	if err != nil {
		if monitor != nil {
			monitor.Close()
		}

		return fmt.Errorf("初始化进程监控器失败: %w", err)
	}

	if monitor == nil {
		return fmt.Errorf("初始化进程监控器失败: 返回的监控器为空")
	}

	s.monitor = monitor
	s.started = true

	return nil
}

// GetProcessInfo 获取当前系统的进程信息。
func (s *ProcessService) GetProcessInfo() ([]model.ProcessInfo, error) {
	if s == nil {
		return nil, fmt.Errorf("进程服务未初始化")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, fmt.Errorf("进程服务已经关闭")
	}

	if !s.started || s.monitor == nil {
		return nil, fmt.Errorf("进程服务尚未启动")
	}

	return s.monitor.GetProcessInfo()
}

// ServiceShutdown 在 Wails 应用关闭时释放监控资源。
func (s *ProcessService) ServiceShutdown() error {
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
