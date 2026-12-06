package monitor

import (
	"sync"
	"testing"
	"time"

	"changeme/internal/model"
)

func TestNetworkRateCalculator(t *testing.T) {
	calculator := NewNetworkRateCalculator()
	start := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)

	first := []model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 1000, BytesRecv: 2000}}
	result := calculator.updateAt(first, start)
	if len(result) != 1 || result[0].SendRate != 0 || result[0].ReceiveRate != 0 {
		t.Fatalf("第一次采样速率应为 0，实际: %+v", result)
	}

	second := []model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 2024, BytesRecv: 4048}}
	result = calculator.updateAt(second, start.Add(time.Second))
	if result[0].SendRate != 1024 {
		t.Errorf("发送速度应为 1024 Bytes/s，实际: %.2f", result[0].SendRate)
	}
	if result[0].ReceiveRate != 2048 {
		t.Errorf("接收速度应为 2048 Bytes/s，实际: %.2f", result[0].ReceiveRate)
	}
}

func TestNetworkRateCounterResetRecovers(t *testing.T) {
	calculator := NewNetworkRateCalculator()
	start := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)

	calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 5000, BytesRecv: 8000}}, start)
	reset := calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 100, BytesRecv: 200}}, start.Add(time.Second))
	if reset[0].SendRate != 0 || reset[0].ReceiveRate != 0 {
		t.Fatalf("计数器回退时速率应为 0，实际: %+v", reset[0])
	}

	recovered := calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 300, BytesRecv: 600}}, start.Add(2*time.Second))
	if recovered[0].SendRate != 200 || recovered[0].ReceiveRate != 400 {
		t.Errorf("计数器重置后应恢复计算，实际发送 %.2f、接收 %.2f", recovered[0].SendRate, recovered[0].ReceiveRate)
	}
}

func TestNetworkRateIndependentCounterReset(t *testing.T) {
	calculator := NewNetworkRateCalculator()
	start := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)

	calculator.updateAt([]model.NetworkInfo{{
		InterfaceName: "WLAN",
		BytesSent:     5000,
		BytesRecv:     8000,
	}}, start)

	// 上传计数器回退时，下载方向仍应独立计算。
	result := calculator.updateAt([]model.NetworkInfo{{
		InterfaceName: "WLAN",
		BytesSent:     100,
		BytesRecv:     9000,
	}}, start.Add(time.Second))
	if result[0].SendRate != 0 {
		t.Errorf("上传计数器回退时发送速度应为 0，实际: %.2f", result[0].SendRate)
	}
	if result[0].ReceiveRate != 1000 {
		t.Errorf("上传计数器回退不应影响下载速度，期望 1000，实际: %.2f", result[0].ReceiveRate)
	}

	// 上传从新基线继续增长，下载方向也继续正常计算。
	next := calculator.updateAt([]model.NetworkInfo{{
		InterfaceName: "WLAN",
		BytesSent:     300,
		BytesRecv:     9500,
	}}, start.Add(2*time.Second))
	if next[0].SendRate != 200 || next[0].ReceiveRate != 500 {
		t.Errorf("两个方向都应从各自新基线恢复计算，实际发送 %.2f、接收 %.2f", next[0].SendRate, next[0].ReceiveRate)
	}
}

func TestNetworkRateTimestampRegressionKeepsNewerSnapshot(t *testing.T) {
	calculator := NewNetworkRateCalculator()
	start := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)

	calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 1000, BytesRecv: 2000}}, start)
	regressed := calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 9000, BytesRecv: 9000}}, start.Add(-time.Second))
	if regressed[0].SendRate != 0 || regressed[0].ReceiveRate != 0 {
		t.Fatalf("时间戳倒退时速率应为 0，实际: %+v", regressed[0])
	}

	next := calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 1100, BytesRecv: 2200}}, start.Add(time.Second))
	if next[0].SendRate != 100 || next[0].ReceiveRate != 200 {
		t.Errorf("时间戳恢复后应基于较新快照计算，实际发送 %.2f、接收 %.2f", next[0].SendRate, next[0].ReceiveRate)
	}
}

func TestNetworkRateDuplicateInterfaces(t *testing.T) {
	calculator := NewNetworkRateCalculator()
	now := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)

	result := calculator.updateAt([]model.NetworkInfo{
		{InterfaceName: "WLAN", BytesSent: 100, BytesRecv: 200},
		{InterfaceName: "WLAN", BytesSent: 900, BytesRecv: 900},
	}, now)
	if len(result) != 1 {
		t.Fatalf("同一批次重复接口应只保留一条，实际: %d", len(result))
	}
	if snapshot := calculator.snapshots["WLAN"]; snapshot.bytesSent != 100 || snapshot.bytesRecv != 200 {
		t.Errorf("应保留第一条接口快照，实际: %+v", snapshot)
	}
}

func TestNetworkRateRemovesMissingInterfaceSnapshots(t *testing.T) {
	calculator := NewNetworkRateCalculator()
	now := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)

	calculator.updateAt([]model.NetworkInfo{
		{InterfaceName: "WLAN", BytesSent: 100, BytesRecv: 200},
		{InterfaceName: "Ethernet", BytesSent: 300, BytesRecv: 400},
	}, now)
	calculator.updateAt([]model.NetworkInfo{
		{InterfaceName: "WLAN", BytesSent: 150, BytesRecv: 250},
	}, now.Add(time.Second))

	if len(calculator.snapshots) != 1 {
		t.Fatalf("消失的接口快照应被清理，实际快照数: %d", len(calculator.snapshots))
	}
	if _, exists := calculator.snapshots["Ethernet"]; exists {
		t.Error("Ethernet 快照应已清理")
	}
}

func TestNetworkRateReset(t *testing.T) {
	calculator := NewNetworkRateCalculator()
	now := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)

	calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 100, BytesRecv: 200}}, now)
	calculator.Reset()
	if len(calculator.snapshots) != 0 {
		t.Fatalf("Reset 后快照应为空，实际: %d", len(calculator.snapshots))
	}

	result := calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 1000, BytesRecv: 2000}}, now.Add(time.Second))
	if result[0].SendRate != 0 || result[0].ReceiveRate != 0 {
		t.Fatalf("Reset 后第一次采样速率应为 0，实际: %+v", result[0])
	}
}

func TestNetworkRateConcurrentUpdates(t *testing.T) {
	calculator := NewNetworkRateCalculator()
	now := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)
	calculator.updateAt([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 100, BytesRecv: 200}}, now)

	var workers sync.WaitGroup
	for i := 0; i < 32; i++ {
		workers.Add(1)
		go func(value uint64) {
			defer workers.Done()
			calculator.Update([]model.NetworkInfo{{InterfaceName: "WLAN", BytesSent: 100 + value, BytesRecv: 200 + value}})
		}(uint64(i + 1))
	}
	workers.Wait()
}
