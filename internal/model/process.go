package model

// Process status values exposed to the frontend.
const (
	ProcessStatusUnknown   = "unknown"
	ProcessStatusRunning   = "running"
	ProcessStatusSuspended = "suspended"
)

// ProcessInfo 表示一个正在运行的系统进程。
type ProcessInfo struct {
	// PID 进程 ID。
	PID int32 `json:"pid"`

	// Name 进程名称。
	Name string `json:"name"`

	// Executable 进程可执行文件路径。
	Executable string `json:"executable"`

	// Status 进程状态。Windows 当前区分 running（未整体挂起）、suspended 和 unknown。
	Status string `json:"status"`

	// Username 运行该进程的用户名称。
	Username string `json:"username"`

	// CPUPercent 进程 CPU 使用率，范围和具体口径由采集层统一。
	CPUPercent float64 `json:"cpuPercent"`

	// MemoryBytes 进程工作集（RSS，即当前驻留的物理内存），单位：字节。
	MemoryBytes uint64 `json:"memoryBytes"`

	// MemoryPercent 进程内存使用率，范围 0～100。
	MemoryPercent float64 `json:"memoryPercent"`

	// CreateTime 进程创建时间，Unix 时间戳，单位：毫秒。
	CreateTime int64 `json:"createTime"`

	// IsSuspended 进程是否处于挂起状态，nil 表示未知或无法检测。
	IsSuspended *bool `json:"isSuspended"`

	// IsResponding 进程的 GUI 窗口是否正在响应，nil 表示不适用或无法确定。
	IsResponding *bool `json:"isResponding"`
}
