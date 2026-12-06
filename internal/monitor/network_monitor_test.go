//go:build windows

package monitor

import (
	"errors"
	"sync"
	"testing"
	"time"

	"changeme/internal/model"
)

func TestNetworkMonitor(t *testing.T) {
	monitor := NewNetworkMonitor()
	if monitor == nil {
		t.Fatal("网络监控实例创建失败")
	}
	defer monitor.Close()

	first, err := monitor.GetNetworkInfo()
	if err != nil {
		t.Fatalf("第一次获取网络信息失败: %v", err)
	}
	if len(first) == 0 {
		t.Fatal("没有获取到网络接口")
	}

	for _, info := range first {
		if info.SendRate != 0 || info.ReceiveRate != 0 {
			t.Errorf("首次采样速度应为 0，接口: %s", info.InterfaceName)
		}
	}

	time.Sleep(2 * time.Second)

	second, err := monitor.GetNetworkInfo()
	if err != nil {
		t.Fatalf("第二次获取网络信息失败: %v", err)
	}
	if len(second) == 0 {
		t.Fatal("第二次采样没有获取到网络接口")
	}

	for _, info := range second {
		if info.SendRate < 0 || info.ReceiveRate < 0 {
			t.Errorf("网络速度不能为负数，接口: %s", info.InterfaceName)
		}
	}
}

func TestNetworkMonitorNilReceiver(t *testing.T) {
	var monitor *NetworkMonitor
	if _, err := monitor.GetNetworkInfo(); err == nil {
		t.Fatal("nil 网络监控器应返回错误")
	}
	monitor.Close()
}

func TestNetworkMonitorGetAfterClose(t *testing.T) {
	monitor := newNetworkMonitor(func() ([]model.NetworkInfo, error) {
		return []model.NetworkInfo{{InterfaceName: "Ethernet"}}, nil
	})
	monitor.Close()
	monitor.Close()

	if _, err := monitor.GetNetworkInfo(); err == nil || err.Error() != "网络监控器已经关闭" {
		t.Fatalf("关闭后应返回生命周期错误，实际: %v", err)
	}
}

func TestNetworkMonitorNilDependencies(t *testing.T) {
	tests := []struct {
		name    string
		monitor *NetworkMonitor
		wantErr string
	}{
		{
			name: "速率计算器为空",
			monitor: &NetworkMonitor{
				collect: func() ([]model.NetworkInfo, error) { return nil, nil },
			},
			wantErr: "网络速率计算器未初始化",
		},
		{
			name: "采集函数为空",
			monitor: &NetworkMonitor{
				rateCalculator: NewNetworkRateCalculator(),
			},
			wantErr: "网络信息采集函数未初始化",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.monitor.GetNetworkInfo(); err == nil || err.Error() != tt.wantErr {
				t.Fatalf("错误 = %v，期望 %q", err, tt.wantErr)
			}
		})
	}
}

func TestNetworkMonitorCollectorError(t *testing.T) {
	wantErr := errors.New("采集失败")
	monitor := newNetworkMonitor(func() ([]model.NetworkInfo, error) {
		return nil, wantErr
	})

	_, err := monitor.GetNetworkInfo()
	if !errors.Is(err, wantErr) {
		t.Fatalf("应保留底层采集错误，实际: %v", err)
	}
}

func TestNetworkMonitorCloseWaitsForActiveCollection(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	monitor := newNetworkMonitor(func() ([]model.NetworkInfo, error) {
		close(entered)
		<-release
		return []model.NetworkInfo{{InterfaceName: "Ethernet", BytesSent: 100}}, nil
	})

	getDone := make(chan struct{})
	go func() {
		defer close(getDone)
		_, _ = monitor.GetNetworkInfo()
	}()

	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("采集函数未启动")
	}

	closeDone := make(chan struct{})
	go func() {
		monitor.Close()
		close(closeDone)
	}()

	select {
	case <-closeDone:
		t.Fatal("采集尚未结束时 Close 不应返回")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)

	select {
	case <-getDone:
	case <-time.After(3 * time.Second):
		t.Fatal("采集操作未能结束")
	}
	select {
	case <-closeDone:
	case <-time.After(3 * time.Second):
		t.Fatal("等待采集结束后 Close 未能返回")
	}

	if _, err := monitor.GetNetworkInfo(); err == nil {
		t.Fatal("Close 返回后不应再允许采集")
	}
}

func TestNetworkMonitorConcurrentClose(t *testing.T) {
	monitor := newNetworkMonitor(func() ([]model.NetworkInfo, error) {
		return []model.NetworkInfo{{InterfaceName: "Ethernet"}}, nil
	})

	const workers = 16
	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			monitor.Close()
		}()
	}
	close(start)
	wg.Wait()

	if _, err := monitor.GetNetworkInfo(); err == nil {
		t.Fatal("并发 Close 完成后不应允许采集")
	}
}
