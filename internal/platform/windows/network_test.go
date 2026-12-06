//go:build windows

package windows

import (
	"reflect"
	"testing"

	"github.com/shirou/gopsutil/v4/net"
)

func TestBuildNetworkInfos(t *testing.T) {
	stats := []net.IOCountersStat{
		{Name: "Ethernet", BytesSent: 1024, BytesRecv: 2048, PacketsSent: 10, PacketsRecv: 20, Errin: 1, Errout: 2},
		{Name: "Wi-Fi", BytesSent: 4096, BytesRecv: 8192},
	}

	interfaces := []net.InterfaceStat{
		{Index: 7, MTU: 1500, Name: "Ethernet", HardwareAddr: "00:11:22:33:44:55", Flags: []string{"up", "broadcast", "running"}},
		{Index: 8, MTU: 1500, Name: "Wi-Fi", Flags: []string{"broadcast"}},
	}

	infos := buildNetworkInfos(stats, interfaces)
	if len(infos) != 2 {
		t.Fatalf("期望得到 2 个网络接口，实际得到 %d 个", len(infos))
	}

	ethernet := infos[0]
	if ethernet.InterfaceName != "Ethernet" || ethernet.InterfaceIndex != 7 {
		t.Errorf("Ethernet 接口映射错误：%+v", ethernet)
	}
	if ethernet.HardwareAddr != "00:11:22:33:44:55" || ethernet.MTU != 1500 || !ethernet.IsUp {
		t.Errorf("Ethernet 元数据映射错误：%+v", ethernet)
	}
	if !reflect.DeepEqual(ethernet.Flags, []string{"up", "broadcast", "running"}) {
		t.Errorf("接口标志 = %#v", ethernet.Flags)
	}
	if ethernet.BytesSent != 1024 || ethernet.BytesRecv != 2048 ||
		ethernet.PacketsSent != 10 || ethernet.PacketsRecv != 20 ||
		ethernet.ErrorsIn != 1 || ethernet.ErrorsOut != 2 {
		t.Errorf("累计统计映射错误：%+v", ethernet)
	}

	wifi := infos[1]
	if wifi.InterfaceIndex != 8 || wifi.MTU != 1500 || wifi.IsUp {
		t.Errorf("Wi-Fi 元数据或状态映射错误：%+v", wifi)
	}
}

func TestBuildNetworkInfosIncludesInterfacesWithoutCounters(t *testing.T) {
	interfaces := []net.InterfaceStat{
		{Index: 9, MTU: 1500, Name: "Disabled Ethernet", Flags: []string{"broadcast"}},
		{Index: 10, MTU: 1500, Name: "Disconnected Wi-Fi", Flags: []string{"broadcast"}},
	}

	infos := buildNetworkInfos(nil, interfaces)
	if len(infos) != 2 {
		t.Fatalf("没有流量计数的接口也应返回，实际数量: %d", len(infos))
	}

	for _, info := range infos {
		if info.IsUp {
			t.Errorf("未启用接口不应标记为 Up：%+v", info)
		}
		if info.BytesSent != 0 || info.BytesRecv != 0 {
			t.Errorf("没有流量统计的接口计数应为 0：%+v", info)
		}
	}
}

func TestBuildNetworkInfosPreservesCountersWithoutInterfaceMetadata(t *testing.T) {
	stats := []net.IOCountersStat{{Name: "Unknown", BytesSent: 100, BytesRecv: 200}}
	infos := buildNetworkInfos(stats, nil)

	if len(infos) != 1 {
		t.Fatalf("期望保留一个统计接口，实际: %d", len(infos))
	}
	if infos[0].InterfaceName != "Unknown" || infos[0].BytesSent != 100 || infos[0].BytesRecv != 200 {
		t.Errorf("统计数据未保留：%+v", infos[0])
	}
}

func TestBuildNetworkInfosCopiesFlags(t *testing.T) {
	flags := []string{"up", "broadcast"}
	infos := buildNetworkInfos(nil, []net.InterfaceStat{{Name: "Ethernet", Flags: flags}})
	flags[0] = "down"
	if infos[0].Flags[0] != "up" {
		t.Fatal("NetworkInfo.Flags 应复制底层接口标志")
	}
}

func TestBuildNetworkInfosDeduplicatesInterfaces(t *testing.T) {
	infos := buildNetworkInfos(
		[]net.IOCountersStat{{Name: "Ethernet", BytesSent: 10}},
		[]net.InterfaceStat{
			{Name: "Ethernet", Index: 1, Flags: []string{"up"}},
			{Name: "Ethernet", Index: 2, Flags: []string{"down"}},
		},
	)
	if len(infos) != 1 {
		t.Fatalf("重复接口应去重，实际: %d", len(infos))
	}
	if infos[0].InterfaceIndex != 1 {
		t.Errorf("应保留第一条接口元数据，实际索引: %d", infos[0].InterfaceIndex)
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
		t.Logf("接口: %s，索引: %d，MAC: %s，MTU: %d，Up: %t，Flags: %v，发送: %d，接收: %d",
			info.InterfaceName, info.InterfaceIndex, info.HardwareAddr, info.MTU, info.IsUp, info.Flags, info.BytesSent, info.BytesRecv)
	}
}
