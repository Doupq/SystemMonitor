//go:build windows

package windows

import (
	"testing"
	"time"

	"changeme/internal/model"
)

func TestGetProcessInfo(t *testing.T) {
	infos, err := GetProcessInfo()
	if err != nil {
		t.Fatalf("获取进程信息失败: %v", err)
	}

	if len(infos) == 0 {
		t.Fatal("没有获取到任何进程")
	}

	t.Logf("成功获取到 %d 个进程", len(infos))

	validCount := 0
	executableCount := 0
	usernameCount := 0
	memoryCount := 0

	for _, info := range infos {
		if info.PID <= 0 {
			t.Errorf("发现无效 PID: %d", info.PID)
			continue
		}

		if info.Name == "" {
			t.Errorf("进程名称为空，PID: %d", info.PID)
			continue
		}

		if info.CreateTime <= 0 {
			t.Errorf("进程创建时间无效，PID: %d", info.PID)
			continue
		}

		if info.Status != model.ProcessStatusUnknown {
			t.Errorf("底层初始进程状态应为 unknown，PID: %d，实际: %q",
				info.PID, info.Status)
		}

		// 创建时间应当是合理的 Unix 毫秒时间戳。
		createTime := time.UnixMilli(info.CreateTime)
		if createTime.After(time.Now()) {
			t.Errorf("进程创建时间晚于当前时间，PID: %d", info.PID)
			continue
		}

		validCount++
		if info.Executable != "" {
			executableCount++
		}
		if info.Username != "" {
			usernameCount++
		}
		if info.MemoryBytes > 0 {
			memoryCount++
		}

		// 只打印前 10 个进程，避免测试日志过长。
		if validCount <= 10 {
			t.Logf(
				"PID: %d，进程名称: %s，内存占用: %.2f MB，创建时间: %s",
				info.PID,
				info.Name,
				float64(info.MemoryBytes)/(1024*1024),
				createTime.Format("2006-01-02 15:04:05"),
			)
		}
	}

	if validCount == 0 {
		t.Fatal("没有发现有效的进程信息")
	}

	t.Logf("有效进程数量: %d", validCount)
	t.Logf("成功获取可执行文件路径的进程数量: %d", executableCount)
	t.Logf("成功获取所属用户的进程数量: %d", usernameCount)
	t.Logf("成功获取内存数据的进程数量: %d", memoryCount)
}
