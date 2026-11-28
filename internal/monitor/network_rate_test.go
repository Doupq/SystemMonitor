package monitor

import (
	"testing"
	"time"

	"changeme/internal/model"
)

func TestNetworkRateCalculator(t *testing.T) {
	calculator := NewNetworkRateCalculator()

	// 第一次采样：只记录累计流量，速率应为 0。
	first := []model.NetworkInfo{
		{
			InterfaceName: "WLAN",
			BytesSent:     1000,
			BytesRecv:     2000,
		},
	}

	result := calculator.Update(first)

	if result[0].SendRate != 0 || result[0].ReceiveRate != 0 {
		t.Fatalf("第一次采样的速率应为 0，实际发送: %.2f，接收: %.2f",
			result[0].SendRate, result[0].ReceiveRate)
	}

	// 将第一次采样时间向前调整 1 秒，便于稳定验证计算结果。
	snapshot := calculator.snapshots["WLAN"]
	snapshot.sampledAt = time.Now().Add(-time.Second)
	calculator.snapshots["WLAN"] = snapshot

	// 第二次采样：发送增加 1024 字节，接收增加 2048 字节。
	second := []model.NetworkInfo{
		{
			InterfaceName: "WLAN",
			BytesSent:     2024,
			BytesRecv:     4048,
		},
	}

	result = calculator.Update(second)

	if result[0].SendRate < 1000 || result[0].SendRate > 1100 {
		t.Errorf("发送速度计算异常，实际: %.2f Bytes/s", result[0].SendRate)
	}

	if result[0].ReceiveRate < 2000 || result[0].ReceiveRate > 2100 {
		t.Errorf("接收速度计算异常，实际: %.2f Bytes/s", result[0].ReceiveRate)
	}

	t.Logf("发送速度: %.2f Bytes/s", result[0].SendRate)
	t.Logf("接收速度: %.2f Bytes/s", result[0].ReceiveRate)
}

func TestNetworkRateFirstSample(t *testing.T) {
	calculator := NewNetworkRateCalculator()

	infos := []model.NetworkInfo{
		{
			InterfaceName: "WLAN",
			BytesSent:     5000,
			BytesRecv:     8000,
		},
	}

	result := calculator.Update(infos)

	if result[0].SendRate != 0 || result[0].ReceiveRate != 0 {
		t.Error("第一次采样的网络速度应该为 0")
	}
}

func TestNetworkRateCounterReset(t *testing.T) {
	calculator := NewNetworkRateCalculator()

	first := []model.NetworkInfo{
		{
			InterfaceName: "WLAN",
			BytesSent:     5000,
			BytesRecv:     8000,
		},
	}

	calculator.Update(first)

	snapshot := calculator.snapshots["WLAN"]
	snapshot.sampledAt = time.Now().Add(-time.Second)
	calculator.snapshots["WLAN"] = snapshot

	// 模拟系统网络计数器重置或接口重新初始化。
	second := []model.NetworkInfo{
		{
			InterfaceName: "WLAN",
			BytesSent:     100,
			BytesRecv:     200,
		},
	}

	result := calculator.Update(second)

	if result[0].SendRate != 0 || result[0].ReceiveRate != 0 {
		t.Error("流量计数器回退时，网络速度应该为 0")
	}
}

func TestNetworkRateMultipleInterfaces(t *testing.T) {
	calculator := NewNetworkRateCalculator()

	first := []model.NetworkInfo{
		{InterfaceName: "WLAN", BytesSent: 1000, BytesRecv: 2000},
		{InterfaceName: "Ethernet", BytesSent: 3000, BytesRecv: 4000},
	}

	calculator.Update(first)

	if len(calculator.snapshots) != 2 {
		t.Errorf("应该记录 2 个网络接口，实际记录: %d", len(calculator.snapshots))
	}
}
