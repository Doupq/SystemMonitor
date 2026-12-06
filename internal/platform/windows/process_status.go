//go:build windows

package windows

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ntdllDLL                 = windows.NewLazySystemDLL("ntdll.dll")
	ntQueryInformationThread = ntdllDLL.NewProc("NtQueryInformationThread")

	user32DLL          = windows.NewLazySystemDLL("user32.dll")
	sendMessageTimeout = user32DLL.NewProc("SendMessageTimeoutW")

	kernel32DLL  = windows.NewLazySystemDLL("kernel32.dll")
	setLastError = kernel32DLL.NewProc("SetLastError")
	getLastError = kernel32DLL.NewProc("GetLastError")
)

const (
	threadSuspendCount = 35

	wmNull          = 0x0000
	smtoBlock       = 0x0001
	smtoAbortIfHung = 0x0002
	windowTimeout   = 1000
)

// ProcessStatus 表示 Windows 进程状态。
type ProcessStatus struct {
	IsSuspended  *bool
	IsResponding *bool
}

// windowEnumData 保存窗口枚举过程中的目标进程信息。
type windowEnumData struct {
	pid          uint32
	foundWindow  bool
	responding   bool
	detectionErr error
}

var (
	// windowEnumContexts 保存正在执行的窗口枚举上下文。
	// LPARAM 只传递整数 token，不向 Windows 传递 Go 对象指针。
	windowEnumContexts sync.Map
	windowEnumToken    atomic.Uintptr

	// EnumWindows 的回调函数指针只创建一次，避免持续消耗 Go callback slots。
	enumWindowsCallbackPtr = windows.NewCallback(enumWindowsCallbackProc)
)

// enumWindowsCallbackProc 处理 EnumWindows 枚举到的顶层窗口。
func enumWindowsCallbackProc(hwnd uintptr, lParam uintptr) uintptr {
	if lParam == 0 {
		return 1
	}

	// EnumWindows 的 LPARAM 在 x/sys/windows 中定义为 unsafe.Pointer。
	// 这里仅从指向 uintptr 的指针读取整数 token，不传递 Go 对象指针。
	token := *(*uintptr)(unsafe.Pointer(lParam))
	value, ok := windowEnumContexts.Load(token)
	if !ok {
		// 上下文不存在时继续枚举，避免意外终止整个枚举过程。
		return 1
	}

	data, ok := value.(*windowEnumData)
	if !ok || data == nil {
		return 1
	}

	window := windows.HWND(hwnd)

	// 只检测可见窗口。
	if !windows.IsWindowVisible(window) {
		return 1
	}

	// 获取窗口所属进程 PID。
	var windowPID uint32
	_, err := windows.GetWindowThreadProcessId(window, &windowPID)
	if err != nil {
		if data.detectionErr == nil {
			data.detectionErr = fmt.Errorf(
				"获取窗口进程 PID 失败: %w", err,
			)
		}
		return 1
	}

	// 跳过不属于目标进程的窗口。
	if windowPID != data.pid {
		return 1
	}

	data.foundWindow = true

	// 检测窗口是否响应。
	responding, err := isWindowResponding(window)
	if err != nil {
		if data.detectionErr == nil {
			data.detectionErr = fmt.Errorf(
				"检测窗口响应状态失败: %w", err,
			)
		}
		return 1
	}

	if responding {
		data.responding = true
	}

	return 1
}

// nextWindowEnumToken 生成非零且唯一的窗口枚举上下文 token。
func nextWindowEnumToken() uintptr {
	for {
		token := windowEnumToken.Add(1)
		if token != 0 {
			return token
		}
	}
}

// getThreadSuspendCount 获取指定线程的挂起计数。
func getThreadSuspendCount(threadHandle windows.Handle) (uint32, error) {
	if err := ntdllDLL.Load(); err != nil {
		return 0, fmt.Errorf("加载 ntdll.dll 失败: %w", err)
	}

	if err := ntQueryInformationThread.Find(); err != nil {
		return 0, fmt.Errorf("找不到 NtQueryInformationThread: %w", err)
	}

	var suspendCount uint32

	status, _, _ := ntQueryInformationThread.Call(
		uintptr(threadHandle),
		uintptr(threadSuspendCount),
		uintptr(unsafe.Pointer(&suspendCount)),
		unsafe.Sizeof(suspendCount),
		0,
	)

	if int32(status) < 0 {
		return 0, fmt.Errorf(
			"查询线程挂起计数失败，NTSTATUS: 0x%08X",
			uint32(status),
		)
	}

	return suspendCount, nil
}

// isWindowResponding 检查指定窗口是否能够及时响应消息。
func isWindowResponding(hwnd windows.HWND) (bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := user32DLL.Load(); err != nil {
		return false, fmt.Errorf("加载 user32.dll 失败: %w", err)
	}

	if err := sendMessageTimeout.Find(); err != nil {
		return false, fmt.Errorf("找不到 SendMessageTimeoutW: %w", err)
	}

	if err := kernel32DLL.Load(); err != nil {
		return false, fmt.Errorf("加载 kernel32.dll 失败: %w", err)
	}

	if err := setLastError.Find(); err != nil {
		return false, fmt.Errorf("找不到 SetLastError: %w", err)
	}

	if err := getLastError.Find(); err != nil {
		return false, fmt.Errorf("找不到 GetLastError: %w", err)
	}

	// 清除当前 OS 线程的 LastError。
	setLastError.Call(0)

	var result uintptr

	ret, _, _ := sendMessageTimeout.Call(
		uintptr(hwnd),
		wmNull,
		0,
		0,
		smtoAbortIfHung|smtoBlock,
		windowTimeout,
		uintptr(unsafe.Pointer(&result)),
	)

	// 必须在同一个 OS 线程中立即读取 LastError。
	lastError, _, _ := getLastError.Call()

	if ret == 0 {
		if lastError != 0 {
			return false, fmt.Errorf(
				"窗口响应检测失败，Windows 错误码: %d",
				lastError,
			)
		}

		return false, fmt.Errorf(
			"窗口响应检测失败，LastError 为 0，无法确定具体原因",
		)
	}

	return true, nil
}

// GetProcessSuspendedStatus 检查指定进程是否所有线程都处于挂起状态。
func GetProcessSuspendedStatus(pid uint32) (*bool, error) {
	if pid == 0 {
		return nil, fmt.Errorf("进程 PID 不能为 0")
	}

	snapshot, err := windows.CreateToolhelp32Snapshot(
		windows.TH32CS_SNAPTHREAD,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("创建线程快照失败: %w", err)
	}
	defer windows.CloseHandle(snapshot)

	var entry windows.ThreadEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	err = windows.Thread32First(snapshot, &entry)
	if err != nil {
		if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
			return nil, fmt.Errorf("系统线程快照为空")
		}
		return nil, fmt.Errorf("枚举第一个线程失败: %w", err)
	}

	found := false
	checkedThreads := 0
	allSuspended := true
	var firstErr error

	for {
		if entry.OwnerProcessID == pid {
			found = true

			threadHandle, openErr := windows.OpenThread(
				windows.THREAD_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE,
				false,
				entry.ThreadID,
			)

			if openErr != nil {
				if firstErr == nil {
					firstErr = fmt.Errorf(
						"打开线程 %d 失败: %w",
						entry.ThreadID,
						openErr,
					)
				}
			} else {
				waitResult, waitErr := windows.WaitForSingleObject(threadHandle, 0)

				if waitErr != nil {
					windows.CloseHandle(threadHandle)

					if firstErr == nil {
						firstErr = fmt.Errorf(
							"检查线程 %d 是否退出失败: %w",
							entry.ThreadID,
							waitErr,
						)
					}
				} else if waitResult == windows.WAIT_OBJECT_0 {
					// 线程已经退出，不参与挂起状态判断。
					windows.CloseHandle(threadHandle)
				} else if waitResult == uint32(windows.WAIT_TIMEOUT) {
					// 线程仍然存在，继续查询挂起计数。
					count, queryErr := getThreadSuspendCount(threadHandle)
					windows.CloseHandle(threadHandle)

					if queryErr != nil {
						if firstErr == nil {
							firstErr = fmt.Errorf(
								"查询线程 %d 挂起计数失败: %w",
								entry.ThreadID,
								queryErr,
							)
						}
					} else {
						checkedThreads++

						if count == 0 {
							allSuspended = false
						}
					}
				} else {
					windows.CloseHandle(threadHandle)

					if firstErr == nil {
						firstErr = fmt.Errorf(
							"线程 %d 返回未知等待结果: %d",
							entry.ThreadID,
							waitResult,
						)
					}
				}
			}
		}

		err = windows.Thread32Next(snapshot, &entry)
		if err != nil {
			if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
				break
			}
			return nil, fmt.Errorf("继续枚举线程失败: %w", err)
		}
	}

	if !found {
		return nil, fmt.Errorf("没有找到 PID 为 %d 的线程", pid)
	}

	if firstErr != nil {
		return nil, firstErr
	}

	if checkedThreads == 0 {
		return nil, fmt.Errorf("PID 为 %d 的进程没有可确认状态的线程", pid)
	}

	result := allSuspended
	return &result, nil
}

// GetProcessRespondingStatus 检查指定进程的可见窗口是否响应。
func GetProcessRespondingStatus(pid uint32) (*bool, error) {
	if pid == 0 {
		return nil, fmt.Errorf("进程 PID 不能为 0")
	}

	// 初始化窗口枚举数据。
	data := windowEnumData{
		pid: pid,
	}

	// 为本次枚举注册独立上下文。LPARAM 传递整数 token，
	// 避免将包含 Go 指针的 windowEnumData 直接传入 Windows。
	token := nextWindowEnumToken()
	windowEnumContexts.Store(token, &data)
	defer windowEnumContexts.Delete(token)

	// 枚举系统中的顶层窗口。所有调用共用同一个全局回调函数指针。
	err := windows.EnumWindows(
		enumWindowsCallbackPtr,
		unsafe.Pointer(&token),
	)

	// EnumWindows 同步执行回调；确保 token 和上下文数据在调用结束前有效。
	runtime.KeepAlive(&token)
	runtime.KeepAlive(&data)

	if err != nil {
		return nil, fmt.Errorf("枚举窗口失败: %w", err)
	}

	// 目标进程没有可见窗口，不适用窗口响应检测。
	if !data.foundWindow {
		return nil, nil
	}

	// 只要有一个窗口正常响应，就可以确认进程有响应窗口。
	if data.responding {
		result := true
		return &result, nil
	}

	// 有窗口检测失败，不能武断地判定为未响应。
	if data.detectionErr != nil {
		return nil, fmt.Errorf(
			"检测 PID 为 %d 的进程窗口响应状态失败: %w",
			pid,
			data.detectionErr,
		)
	}

	// 当前 API 无法可靠区分超时和其他一般性失败。
	return nil, fmt.Errorf(
		"PID 为 %d 的进程所有可见窗口均未能确认响应状态",
		pid,
	)
}
