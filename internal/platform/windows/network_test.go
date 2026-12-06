//go:build windows

package windows

import (
	"testing"
)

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
		t.Logf("接口状态: %t", info.IsUp)
		t.Logf("累计发送: %.2f MB", float64(info.BytesSent)/1024/1024)
		t.Logf("累计接收: %.2f MB", float64(info.BytesRecv)/1024/1024)
		t.Logf("发送数据包: %d", info.PacketsSent)
		t.Logf("接收数据包: %d", info.PacketsRecv)
		t.Logf("接收错误: %d", info.ErrorsIn)
		t.Logf("发送错误: %d", info.ErrorsOut)
	}
}
