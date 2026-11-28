package model

// ProcessCPUSample 表示一次进程 CPU 原始采样数据。
type ProcessCPUSample struct {
	PID            int32
	CreateTime     int64
	CPUTimeSeconds float64
}
