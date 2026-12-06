package monitor

import (
	"math"
	"testing"
	"time"
)

// TestCalculateProcessCPUPercent 测试进程 CPU 使用率计算。
func TestCalculateProcessCPUPercent(t *testing.T) {
	tests := []struct {
		name            string
		cpuTimeDelta    float64
		elapsedSeconds  float64
		logicalCPUCount int
		expected        float64
	}{
		{
			name:            "单个逻辑核心使用一秒",
			cpuTimeDelta:    1,
			elapsedSeconds:  1,
			logicalCPUCount: 20,
			expected:        5,
		},
		{
			name:            "单个逻辑核心使用两秒",
			cpuTimeDelta:    2,
			elapsedSeconds:  2,
			logicalCPUCount: 20,
			expected:        5,
		},
		{
			name:            "全部逻辑核心满载",
			cpuTimeDelta:    20,
			elapsedSeconds:  1,
			logicalCPUCount: 20,
			expected:        100,
		},
		{
			name:            "半数逻辑核心满载",
			cpuTimeDelta:    10,
			elapsedSeconds:  1,
			logicalCPUCount: 20,
			expected:        50,
		},
		{
			name:            "不同逻辑处理器数量",
			cpuTimeDelta:    1,
			elapsedSeconds:  1,
			logicalCPUCount: 8,
			expected:        12.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := calculateProcessCPUPercent(
				tt.cpuTimeDelta,
				tt.elapsedSeconds,
				tt.logicalCPUCount,
			)

			if math.Abs(actual-tt.expected) > 0.0001 {
				t.Errorf(
					"CPU 使用率计算错误，期望: %.2f%%，实际: %.2f%%",
					tt.expected,
					actual,
				)
			}
		})
	}
}

// TestProcessCPUCalculator 测试进程 CPU 快照计算器。
func TestProcessCPUCalculator(t *testing.T) {
	calculator, err := NewProcessCPUCalculator(20)
	if err != nil {
		t.Fatalf("创建 CPU 计算器失败: %v", err)
	}

	start := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)

	// 第一次采样：新进程的 CPU 使用率应该为 0。
	first := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 2},
	}, start)

	if len(first) != 1 || first[0].CPUPercent != 0 {
		t.Fatalf("第一次采样结果错误: %+v", first)
	}

	// 第二次采样：CPU 时间增加 1 秒，采样间隔 1 秒。
	second := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 3},
	}, start.Add(time.Second))

	expected := 5.0
	if len(second) != 1 ||
		math.Abs(second[0].CPUPercent-expected) > 0.0001 {
		t.Fatalf("第二次采样结果错误，期望 %.2f%%，实际: %+v",
			expected, second)
	}

	// 第三次采样：PID 相同，但创建时间不同，说明是新进程。
	third := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 200, CPUTimeSeconds: 10},
	}, start.Add(2*time.Second))

	if len(third) != 1 || third[0].CPUPercent != 0 {
		t.Fatalf("PID 复用处理错误: %+v", third)
	}

	// 第四次采样：新进程继续运行，CPU 时间增加 2 秒。
	fourth := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 200, CPUTimeSeconds: 12},
	}, start.Add(3*time.Second))

	expected = 10.0
	if len(fourth) != 1 ||
		math.Abs(fourth[0].CPUPercent-expected) > 0.0001 {
		t.Fatalf("PID 复用后的连续采样错误，期望 %.2f%%，实际: %+v",
			expected, fourth)
	}

	t.Log("首次采样、连续采样和 PID 复用测试通过")
}

// TestProcessCPUCalculatorProcessExit 测试进程退出后的快照清理。
func TestProcessCPUCalculatorProcessExit(t *testing.T) {
	calculator, err := NewProcessCPUCalculator(20)
	if err != nil {
		t.Fatalf("创建 CPU 计算器失败: %v", err)
	}

	start := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)

	calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 2},
		{PID: 2000, CreateTime: 200, CPUTimeSeconds: 5},
	}, start)

	// 第二次采样中，PID 1000 已经退出。
	results := calculator.Update([]ProcessCPUSample{
		{PID: 2000, CreateTime: 200, CPUTimeSeconds: 6},
	}, start.Add(time.Second))

	if len(results) != 1 || results[0].PID != 2000 {
		t.Fatalf("进程退出后结果不正确: %+v", results)
	}

	if _, exists := calculator.snapshots[1000]; exists {
		t.Fatal("已退出进程的快照没有被清理")
	}

	t.Log("进程退出后的快照清理测试通过")
}

// TestProcessCPUCalculatorEdgeCases 测试采样器的边界情况。
func TestProcessCPUCalculatorEdgeCases(t *testing.T) {
	calculator, err := NewProcessCPUCalculator(20)
	if err != nil {
		t.Fatalf("创建 CPU 计算器失败: %v", err)
	}

	start := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)

	// 建立第一次有效快照。
	calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 5},
	}, start)

	// CPU 累计时间倒退：本次不应产生负数。
	reset := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 2},
	}, start.Add(time.Second))

	if len(reset) != 1 || reset[0].CPUPercent != 0 {
		t.Fatalf("CPU 时间倒退处理错误: %+v", reset)
	}

	// 计数器重置后继续采样，应从新快照计算。
	next := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 3},
	}, start.Add(2*time.Second))

	if len(next) != 1 ||
		math.Abs(next[0].CPUPercent-5) > 0.0001 {
		t.Fatalf("CPU 时间重置后的计算错误: %+v", next)
	}

	// 采样时间没有前进：不应产生异常百分比。
	backward := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 4},
	}, start.Add(time.Second))

	if len(backward) != 1 || backward[0].CPUPercent != 0 {
		t.Fatalf("采样时间倒退处理错误: %+v", backward)
	}

	// 时间倒退的采样不能覆盖较新的快照；后续计算应从最后一次有效快照继续。
	recovered := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 5},
	}, start.Add(3*time.Second))

	if len(recovered) != 1 ||
		math.Abs(recovered[0].CPUPercent-10) > 0.0001 {
		t.Fatalf("采样时间倒退后的连续计算错误，期望 10%%，实际: %+v", recovered)
	}

	// 空进程列表：应清理之前的快照。
	empty := calculator.Update([]ProcessCPUSample{}, start.Add(3*time.Second))

	if len(empty) != 0 {
		t.Fatalf("空进程列表应返回空结果，实际: %+v", empty)
	}

	if len(calculator.snapshots) != 0 {
		t.Fatalf("空进程列表后仍存在旧快照: %+v", calculator.snapshots)
	}

	t.Log("CPU 时间倒退、采样时间倒退和空列表测试通过")
}


// TestProcessCPUCalculatorIgnoresDuplicatePIDs verifies that one process is
// represented only once in a sampling batch.
func TestProcessCPUCalculatorIgnoresDuplicatePIDs(t *testing.T) {
	calculator, err := NewProcessCPUCalculator(20)
	if err != nil {
		t.Fatalf("创建 CPU 计算器失败: %v", err)
	}

	start := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)

	first := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 1},
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 2},
	}, start)

	if len(first) != 1 {
		t.Fatalf("重复 PID 应只保留一条结果，实际: %+v", first)
	}

	second := calculator.Update([]ProcessCPUSample{
		{PID: 1000, CreateTime: 100, CPUTimeSeconds: 2},
	}, start.Add(time.Second))

	if len(second) != 1 || math.Abs(second[0].CPUPercent-5) > 0.0001 {
		t.Fatalf("重复 PID 不应覆盖首次快照，期望 5%%，实际: %+v", second)
	}
}
