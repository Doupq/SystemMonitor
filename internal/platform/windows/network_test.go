//go:build windows

package windows

import (
	"reflect"
	"testing"

	"github.com/shirou/gopsutil/v4/net"
)

func TestBuildNetworkInfos(t *testing.T) {
	stats := []net.IOCountersStat{
		{
			Name:        "Ethernet",
			BytesSent:   1024,
			BytesRecv:   2048,
			PacketsSent: 10,
			PacketsRecv: 20,
			Errin:       1,
			Errout:      2,
		},
		{
			Name:      "Wi-Fi",
			BytesSent: 4096,
			BytesRecv: 8192,
		},
	}

	interfaces := []net.InterfaceStat{
		{
			Index:        7,
			MTU:          1500,
			Name:         "Ethernet",
			HardwareAddr: "00:11:22:33:44:55",
			Flags:        []string{"up", "broadcast", "running"},
		},
		{
			Index: 8,
			MTU:   1500,
			Name:  "Wi-Fi",
			Flags: []string{"broadcast"},
		},
	}

	infos := buildNetworkInfos(stats, interfaces)
	if len(infos) != 2 {
		t.Fatalf("期望得到 2 个网络接口，实际得到 %d 个", len(infos))
	}

	ethernet := infos[0]
	if ethernet.InterfaceName != "Ethernet" {
		t.Errorf("接口名称 = %q，期望 Ethernet", ethernet.InterfaceName)
	}
	if ethernet.InterfaceIndex != 7 {
		t.Errorf("接口索引 = %d，期望 7", ethernet.InterfaceIndex)
	}
	if ethernet.HardwareAddr != "00:11:22:33:44:55" {
		t.Errorf("MAC 地址 = %q，期望 00:11:22:33:44:55", ethernet.HardwareAddr)
	}
	if ethernet.MTU != 1500 {
		t.Errorf("MTU = %d，期望 1500", ethernet.MTU)
	}
	if !ethernet.IsUp {
		t.Error("包含 up 标志的接口应处于启用状态")
	}
	if !reflect.DeepEqual(ethernet.Flags, []string{"up", "broadcast", "running"}) {
		t.Errorf("接口标志 = %#v", ethernet.Flags)
	}
	if ethernet.BytesSent != 1024 || ethernet.BytesRecv != 2048 {
		t.Errorf("累计流量未正确映射：发送 %d，接收 %d", ethernet.BytesSent, ethernet.BytesRecv)
	}
	if ethernet.PacketsSent != 10 || ethernet.PacketsRecv != 20 {
		t.Errorf("数据包数量未正确映射：发送 %d，接收 %d", ethernet.PacketsSent, ethernet.PacketsRecv)
	}
	if ethernet.ErrorsIn != 1 || ethernet.ErrorsOut != 2 {
		t.Errorf("错误计数未正确映射：接收 %d，发送 %d", ethernet.ErrorsIn, ethernet.ErrorsOut)
	}

	wifi := infos[1]
	if wifi.InterfaceIndex != 8 || wifi.MTU != 1500 {
		t.Errorf("Wi-Fi 元数据映射错误：索引 %d，MTU %d", wifi.InterfaceIndex, wifi.MTU)
	}
	if wifi.IsUp {
		t.Error("不包含 up 标志的接口不应标记为启用")
	}
}

func TestBuildNetworkInfosWithoutMatchingInterface(t *testing.T) {
	stats := []net.IOCountersStat{
		{Name: "Unknown", BytesSent: 100, BytesRecv: 200},
	}

	infos := buildNetworkInfos(stats, nil)
	if len(infos) != 1 {
		t.Fatalf("期望得到 1 个网络接口，实际得到 %d 个", len(infos))
	}

	info := infos[0]
	if info.InterfaceName != "Unknown" || info.BytesSent != 100 || info.BytesRecv != 200 {
		t.Errorf("累计流量信息未保留：%+v", info)
	}
	if info.InterfaceIndex != 0 || info.HardwareAddr != "" || info.MTU != 0 || info.IsUp {
		t.Errorf("缺少接口元数据时应使用零值：%+v", info)
	}
	if len(info.Flags) != 0 {
		t.Errorf("缺少接口元数据时标志应为空，实际为 %#v", info.Flags)
	}
}

func TestBuildNetworkInfosCopiesFlags(t *testing.T) {
	flags := []string{"up", "broadcast"}
	interfaces := []net.InterfaceStat{
		{Name: "Ethernet", Flags: flags},
	}
	stats := []net.IOCountersStat{{Name: "Ethernet"}}

	infos := buildNetworkInfos(stats, interfaces)
	flags[0] = "down"

	if infos[0].Flags[0] != "up" {
		t.Fatal("NetworkInfo.Flags 应复制底层接口标志，不能与采集结果共享切片")
	}
}

func TestContainsFlag(t *testing.T) {
	tests := []struct {
		name   string
		flags  []string
		target string
		want   bool
	}{
		{name: "存在", flags: []string{"up", "broadcast"}, target: "up", want: true},
		{name: "不存在", flags: []string{"broadcast"}, target: "up", want: false},
		{name: "空列表", flags: nil, target: "up", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsFlag(tt.flags, tt.target); got != tt.want {
				t.Errorf("containsFlag(%v, %q) = %t，期望 %t", tt.flags, tt.target, got, tt.want)
			}
		})
	}
}

func TestGetNetworkInfo(t *testing.T) {
	infos, err := GetNetworkInfo()
	if err != nil {
		t.Fatalf("获取网络信息失败: %v", err)
	}

	if len(infos) == 0 {
		t.Fatal("没有获取到任何网络接口")
	}

	for i, info := range infos {
		if info.InterfaceName == "" {
			t.Errorf("第 %d 个网络接口名称为空", i+1)
		}

		t.Logf("网络接口 %d", i+1)
		t.Logf("接口名称: %s", info.InterfaceName)
		t.Logf("接口索引: %d", info.InterfaceIndex)
		t.Logf("MAC 地址: %s", info.HardwareAddr)
		t.Logf("MTU: %d", info.MTU)
		t.Logf("接口标志: %v", info.Flags)
		t.Logf("接口状态: %t", info.IsUp)
		t.Logf("累计发送: %.2f MB", float64(info.BytesSent)/1024/1024)
		t.Logf("累计接收: %.2f MB", float64(info.BytesRecv)/1024/1024)
		t.Logf("发送数据包: %d", info.PacketsSent)
		t.Logf("接收数据包: %d", info.PacketsRecv)
		t.Logf("接收错误: %d", info.ErrorsIn)
		t.Logf("发送错误: %d", info.ErrorsOut)
	}
}
