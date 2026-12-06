//go:build windows

package monitor

import (
	"testing"
	"time"
)

func TestNetworkMonitor(t *testing.T) {
	monitor := NewNetworkMonitor()

	if monitor == nil {
		t.Fatal("网络监控实例创建失败")
	}

	// 第一次采样。
	first, err := monitor.GetNetworkInfo()
	if err != nil {
		t.Fatalf("第一次获取网络信息失败: %v", err)
	}

	if len(first) == 0 {
		t.Fatal("没有获取到网络接口")
	}

	t.Logf("第一次采样获取到 %d 个网络接口", len(first))

	for _, info := range first {
		t.Logf(
			"接口: %s，发送速度: %.2f Bytes/s，接收速度: %.2f Bytes/s",
			info.InterfaceName,
			info.SendRate,
			info.ReceiveRate,
		)

		if info.SendRate != 0 || info.ReceiveRate != 0 {
			t.Errorf("首次采样速度应为 0，接口: %s", info.InterfaceName)
		}
	}

	// 等待一段时间，让网络累计流量有机会发生变化。
	t.Log("等待 2 秒后进行第二次采样...")

	time.Sleep(2 * time.Second)

	// 第二次采样。
	second, err := monitor.GetNetworkInfo()
	if err != nil {
		t.Fatalf("第二次获取网络信息失败: %v", err)
	}

	if len(second) == 0 {
		t.Fatal("第二次采样没有获取到网络接口")
	}

	t.Logf("第二次采样获取到 %d 个网络接口", len(second))

	for _, info := range second {
		t.Logf(
			"接口: %s，发送速度: %.2f Bytes/s，接收速度: %.2f Bytes/s",
			info.InterfaceName,
			info.SendRate,
			info.ReceiveRate,
		)

		if info.SendRate < 0 || info.ReceiveRate < 0 {
			t.Errorf("网络速度不能为负数，接口: %s", info.InterfaceName)
		}
	}
}
