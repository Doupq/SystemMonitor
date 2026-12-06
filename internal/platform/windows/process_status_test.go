//go:build windows

package windows

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// testPoint 表示 Windows POINT 结构体。
type testPoint struct {
	X int32
	Y int32
}

// testMSG 表示 Windows MSG 结构体。
type testMSG struct {
	Hwnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       testPoint
	LPrivate uint32
}

// testWNDCLASSEX 表示 Windows WNDCLASSEXW 结构体。
type testWNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

var (
	ntSuspendProcess = ntdllDLL.NewProc("NtSuspendProcess")
	ntResumeProcess  = ntdllDLL.NewProc("NtResumeProcess")
)

var (
	testUser32DLL   = windows.NewLazySystemDLL("user32.dll")
	testKernel32DLL = windows.NewLazySystemDLL("kernel32.dll")

	testRegisterClassEx  = testUser32DLL.NewProc("RegisterClassExW")
	testCreateWindowEx   = testUser32DLL.NewProc("CreateWindowExW")
	testShowWindow       = testUser32DLL.NewProc("ShowWindow")
	testGetMessage       = testUser32DLL.NewProc("GetMessageW")
	testTranslateMessage = testUser32DLL.NewProc("TranslateMessage")
	testDispatchMessage  = testUser32DLL.NewProc("DispatchMessageW")
	testDefWindowProc    = testUser32DLL.NewProc("DefWindowProcW")
	testPostQuitMessage  = testUser32DLL.NewProc("PostQuitMessage")
	testDestroyWindow    = testUser32DLL.NewProc("DestroyWindow")
	testUnregisterClass  = testUser32DLL.NewProc("UnregisterClassW")

	testGetModuleHandle = testKernel32DLL.NewProc("GetModuleHandleW")
)

func TestGetCurrentThreadSuspendCount(t *testing.T) {
	threadID := windows.GetCurrentThreadId()

	threadHandle, err := windows.OpenThread(
		windows.THREAD_QUERY_LIMITED_INFORMATION,
		false,
		threadID,
	)
	if err != nil {
		t.Fatalf("打开当前线程失败: %v", err)
	}
	defer windows.CloseHandle(threadHandle)

	count, err := getThreadSuspendCount(threadHandle)
	if err != nil {
		t.Fatalf("获取线程挂起计数失败: %v", err)
	}

	fmt.Printf("当前进程 PID: %d\n", os.Getpid())
	fmt.Printf("当前线程 TID: %d\n", threadID)
	fmt.Printf("线程挂起计数: %d\n", count)
}

func TestGetProcessSuspendedStatus(t *testing.T) {
	pid := uint32(os.Getpid())

	result, err := GetProcessSuspendedStatus(pid)
	if err != nil {
		t.Fatalf("检测当前进程挂起状态失败: %v", err)
	}

	if result == nil {
		t.Fatal("检测结果不应为 nil")
	}

	fmt.Printf("当前进程 PID: %d\n", pid)
	fmt.Printf("是否全部线程已挂起: %v\n", *result)
}

func TestGetProcessSuspendedStatusInvalidPID(t *testing.T) {
	result, err := GetProcessSuspendedStatus(0)

	if err == nil {
		t.Fatal("PID 为 0 时应该返回错误")
	}

	if result != nil {
		t.Fatal("PID 为 0 时检测结果应该为 nil")
	}

	t.Logf("正确拒绝无效 PID: %v", err)
}

// startTestProcess 启动一个持续运行的测试子进程。
func startTestProcess(t *testing.T) *exec.Cmd {
	t.Helper()

	cmd := exec.Command(
		os.Args[0],
		"-test.run=^TestProcessStatusHelper$",
	)

	cmd.Env = append(os.Environ(), "PROCESS_STATUS_HELPER=1")

	if err := cmd.Start(); err != nil {
		t.Fatalf("启动测试子进程失败: %v", err)
	}

	// 给子进程一点时间完成启动。
	time.Sleep(300 * time.Millisecond)

	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})

	return cmd
}

// TestProcessStatusHelper 是专门供父测试进程启动的辅助测试。
func TestProcessStatusHelper(t *testing.T) {
	if os.Getenv("PROCESS_STATUS_HELPER") != "1" {
		return
	}

	// 持续运行，等待父进程挂起或终止自己。
	for {
		time.Sleep(time.Hour)
	}
}

func TestStartTestProcess(t *testing.T) {
	cmd := startTestProcess(t)

	pid := uint32(cmd.Process.Pid)

	result, err := GetProcessSuspendedStatus(pid)
	if err != nil {
		t.Fatalf("检测测试子进程状态失败: %v", err)
	}

	if result == nil {
		t.Fatal("测试子进程状态不应为 nil")
	}

	if *result {
		t.Fatal("测试子进程刚启动时不应该处于挂起状态")
	}

	t.Logf("测试子进程 PID: %d", pid)
	t.Log("测试子进程正常运行，挂起状态为 false")
}

// suspendTestProcess 挂起测试子进程。
func suspendTestProcess(pid uint32) error {
	if err := ntdllDLL.Load(); err != nil {
		return fmt.Errorf("加载 ntdll.dll 失败: %w", err)
	}

	if err := ntSuspendProcess.Find(); err != nil {
		return fmt.Errorf("找不到 NtSuspendProcess: %w", err)
	}

	processHandle, err := windows.OpenProcess(
		windows.PROCESS_SUSPEND_RESUME,
		false,
		pid,
	)
	if err != nil {
		return fmt.Errorf("打开测试子进程失败: %w", err)
	}
	defer windows.CloseHandle(processHandle)

	status, _, _ := ntSuspendProcess.Call(uintptr(processHandle))
	if int32(status) < 0 {
		return fmt.Errorf("挂起测试子进程失败，NTSTATUS: 0x%08X", uint32(status))
	}

	return nil
}

// resumeTestProcess 恢复测试子进程。
func resumeTestProcess(pid uint32) error {
	if err := ntdllDLL.Load(); err != nil {
		return fmt.Errorf("加载 ntdll.dll 失败: %w", err)
	}

	if err := ntResumeProcess.Find(); err != nil {
		return fmt.Errorf("找不到 NtResumeProcess: %w", err)
	}

	processHandle, err := windows.OpenProcess(
		windows.PROCESS_SUSPEND_RESUME,
		false,
		pid,
	)
	if err != nil {
		return fmt.Errorf("打开测试子进程失败: %w", err)
	}
	defer windows.CloseHandle(processHandle)

	status, _, _ := ntResumeProcess.Call(uintptr(processHandle))
	if int32(status) < 0 {
		return fmt.Errorf("恢复测试子进程失败，NTSTATUS: 0x%08X", uint32(status))
	}

	return nil
}

func TestGetProcessSuspendedStatusRealSuspension(t *testing.T) {
	cmd := startTestProcess(t)
	pid := uint32(cmd.Process.Pid)

	// 先确认子进程正常运行。
	result, err := GetProcessSuspendedStatus(pid)
	if err != nil {
		t.Fatalf("检测子进程初始状态失败: %v", err)
	}
	if result == nil || *result {
		t.Fatal("子进程初始状态应该为未挂起")
	}

	// 注册恢复保护。该清理函数会先于 startTestProcess 的 Kill 清理执行。
	suspended := false
	t.Cleanup(func() {
		if suspended {
			if err := resumeTestProcess(pid); err != nil {
				t.Errorf("测试清理时恢复子进程失败: %v", err)
			} else {
				suspended = false
			}
		}
	})

	// 挂起整个测试子进程。
	if err := suspendTestProcess(pid); err != nil {
		t.Fatalf("挂起测试子进程失败: %v", err)
	}
	suspended = true

	// 验证挂起状态。
	result, err = GetProcessSuspendedStatus(pid)
	if err != nil {
		t.Fatalf("检测子进程挂起状态失败: %v", err)
	}
	if result == nil {
		t.Fatal("挂起状态检测结果不应为 nil")
	}
	if !*result {
		t.Fatal("子进程已经挂起，但检测结果为 false")
	}

	t.Logf("子进程 PID: %d", pid)
	t.Log("成功检测到子进程全部线程已挂起")

	// 主动恢复子进程。
	if err := resumeTestProcess(pid); err != nil {
		t.Fatalf("恢复测试子进程失败: %v", err)
	}
	suspended = false

	// 验证恢复后的状态。
	result, err = GetProcessSuspendedStatus(pid)
	if err != nil {
		t.Fatalf("检测恢复后的子进程状态失败: %v", err)
	}
	if result == nil || *result {
		t.Fatal("子进程恢复后，状态应该为未挂起")
	}

	t.Log("子进程恢复成功，挂起状态为 false")
}

// TestGetProcessRespondingStatusInvalidPID 测试无效 PID。
func TestGetProcessRespondingStatusInvalidPID(t *testing.T) {
	result, err := GetProcessRespondingStatus(0)

	if err == nil {
		t.Fatal("PID 为 0 时应该返回错误")
	}

	if result != nil {
		t.Fatal("PID 为 0 时检测结果应该为 nil")
	}

	t.Logf("正确拒绝无效 PID: %v", err)
}

// TestGetProcessRespondingStatusNoWindow 测试没有可见窗口的进程。
func TestGetProcessRespondingStatusNoWindow(t *testing.T) {
	cmd := startTestProcess(t)

	pid := uint32(cmd.Process.Pid)

	result, err := GetProcessRespondingStatus(pid)
	if err != nil {
		t.Fatalf("检测测试子进程窗口状态失败: %v", err)
	}

	if result != nil {
		t.Fatalf("测试子进程没有可见窗口时，结果应该为 nil，实际为 %v", *result)
	}

	t.Logf("测试子进程 PID: %d", pid)
	t.Log("没有可见窗口，响应状态为 nil")
}

// testBlockWindowMessages 控制 GUI 测试窗口是否阻塞消息处理。
var testBlockWindowMessages int32

// testWindowProc 是 GUI 测试窗口的消息处理函数。
func testWindowProc(
	hwnd uintptr,
	msg uint32,
	wParam uintptr,
	lParam uintptr,
) uintptr {
	// WM_DESTROY：窗口销毁时通知消息循环退出。
	if msg == 0x0002 {
		testPostQuitMessage.Call(0)
		return 0
	}

	// 阻塞模式下，模拟 GUI 窗口线程卡死。
	if atomic.LoadInt32(&testBlockWindowMessages) != 0 {
		time.Sleep(10 * time.Second)
	}

	ret, _, _ := testDefWindowProc.Call(
		hwnd,
		uintptr(msg),
		wParam,
		lParam,
	)

	return ret
}

// 保存窗口过程回调函数指针。
var testWindowProcCallback = windows.NewCallback(testWindowProc)

// createTestGUIWindow 创建一个可见的 GUI 测试窗口。
func createTestGUIWindow() (uintptr, error) {
	if err := testUser32DLL.Load(); err != nil {
		return 0, fmt.Errorf("加载 user32.dll 失败: %w", err)
	}

	if err := testKernel32DLL.Load(); err != nil {
		return 0, fmt.Errorf("加载 kernel32.dll 失败: %w", err)
	}

	className, err := windows.UTF16PtrFromString("SystemMonitorTestWindow")
	if err != nil {
		return 0, fmt.Errorf("转换窗口类名称失败: %w", err)
	}

	windowName, err := windows.UTF16PtrFromString("SystemMonitor GUI Test")
	if err != nil {
		return 0, fmt.Errorf("转换窗口标题失败: %w", err)
	}

	hInstance, _, _ := testGetModuleHandle.Call(0)
	if hInstance == 0 {
		return 0, fmt.Errorf("获取程序模块句柄失败")
	}

	windowClass := testWNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(testWNDCLASSEX{})),
		Style:         0x0002 | 0x0001,
		LpfnWndProc:   testWindowProcCallback,
		HInstance:     hInstance,
		LpszClassName: className,
	}

	atom, _, callErr := testRegisterClassEx.Call(
		uintptr(unsafe.Pointer(&windowClass)),
	)
	if atom == 0 {
		return 0, fmt.Errorf("注册窗口类失败: %w", callErr)
	}

	const wsOverlappedWindow = 0x00CF0000

	hwnd, _, callErr := testCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowName)),
		wsOverlappedWindow,
		100,
		100,
		400,
		300,
		0,
		0,
		hInstance,
		0,
	)

	if hwnd == 0 {
		testUnregisterClass.Call(
			uintptr(unsafe.Pointer(className)),
			hInstance,
		)
		return 0, fmt.Errorf("创建测试窗口失败: %w", callErr)
	}

	testShowWindow.Call(hwnd, 5)

	return hwnd, nil
}

// runTestGUIMessageLoop 运行 GUI 测试窗口的消息循环。
func runTestGUIMessageLoop() error {
	if err := testUser32DLL.Load(); err != nil {
		return fmt.Errorf("加载 user32.dll 失败: %w", err)
	}

	if err := testGetMessage.Find(); err != nil {
		return fmt.Errorf("找不到 GetMessageW: %w", err)
	}

	var msg testMSG

	for {
		ret, _, callErr := testGetMessage.Call(
			uintptr(unsafe.Pointer(&msg)),
			0,
			0,
			0,
		)

		// GetMessageW 返回 -1 表示错误。
		if int32(ret) == -1 {
			return fmt.Errorf("获取 Windows 消息失败: %w", callErr)
		}

		// 返回 0 表示收到 WM_QUIT。
		if ret == 0 {
			return nil
		}

		testTranslateMessage.Call(
			uintptr(unsafe.Pointer(&msg)),
		)

		testDispatchMessage.Call(
			uintptr(unsafe.Pointer(&msg)),
		)
	}
}

// TestGUIWindowHelper 是专门供父测试进程启动的 GUI 辅助进程。
func TestGUIWindowHelper(t *testing.T) {
	if os.Getenv("PROCESS_STATUS_GUI_HELPER") != "1" {
		return
	}

	// 窗口创建和消息循环必须在同一个 OS 线程中执行。
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// 单独启动一个 goroutine 监听父进程发送的控制信号。
	go func() {
		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			switch scanner.Text() {
			case "block":
				atomic.StoreInt32(&testBlockWindowMessages, 1)

			case "unblock":
				atomic.StoreInt32(&testBlockWindowMessages, 0)
			}
		}
	}()

	hwnd, err := createTestGUIWindow()
	if err != nil {
		t.Fatalf("创建 GUI 测试窗口失败: %v", err)
	}

	t.Logf("GUI 测试窗口创建成功，HWND: 0x%X", hwnd)

	if err := runTestGUIMessageLoop(); err != nil {
		t.Fatalf("GUI 消息循环运行失败: %v", err)
	}
}

// startTestGUIProcess 启动 GUI 测试子进程，并建立控制管道。
func startTestGUIProcess(t *testing.T) (*exec.Cmd, io.WriteCloser) {
	t.Helper()

	cmd := exec.Command(
		os.Args[0],
		"-test.run=^TestGUIWindowHelper$",
	)

	cmd.Env = append(os.Environ(), "PROCESS_STATUS_GUI_HELPER=1")

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("创建 GUI 子进程输入管道失败: %v", err)
	}

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		t.Fatalf("启动 GUI 测试子进程失败: %v", err)
	}

	t.Cleanup(func() {
		_ = stdin.Close()

		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})

	return cmd, stdin
}

// TestGetProcessRespondingStatusGUIWindow 测试正常响应的 GUI 窗口。
func TestGetProcessRespondingStatusGUIWindow(t *testing.T) {
	cmd, _ := startTestGUIProcess(t)
	pid := uint32(cmd.Process.Pid)

	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		result, err := GetProcessRespondingStatus(pid)

		if err == nil && result != nil && *result {
			t.Logf("GUI 测试进程 PID: %d", pid)
			t.Log("成功检测到 GUI 窗口正常响应")
			return
		}

		time.Sleep(100 * time.Millisecond)
	}

	t.Fatalf("等待超时：GUI 测试进程 PID %d 未检测到正常响应的窗口", pid)
}

// TestGetProcessRespondingStatusGUIBlocked
// 测试 GUI 窗口阻塞消息处理时的检测结果。
func TestGetProcessRespondingStatusGUIBlocked(t *testing.T) {
	cmd, control := startTestGUIProcess(t)
	pid := uint32(cmd.Process.Pid)

	// 首先确认窗口正常响应。
	deadline := time.Now().Add(5 * time.Second)
	ready := false

	for time.Now().Before(deadline) {
		result, err := GetProcessRespondingStatus(pid)

		if err == nil && result != nil && *result {
			ready = true
			break
		}

		time.Sleep(100 * time.Millisecond)
	}

	if !ready {
		t.Fatal("GUI 测试窗口启动失败，未能确认正常响应")
	}

	t.Log("GUI 窗口初始状态正常")

	// 向子进程发送阻塞消息。
	if _, err := fmt.Fprintln(control, "block"); err != nil {
		t.Fatalf("发送 GUI 阻塞指令失败: %v", err)
	}

	// 给子进程的控制 goroutine 一点时间处理指令。
	time.Sleep(200 * time.Millisecond)

	// 等待检测到窗口无法响应。
	deadline = time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		result, err := GetProcessRespondingStatus(pid)

		if err != nil {
			if result != nil {
				t.Fatalf("检测出错时结果应该为 nil，实际为 %v", *result)
			}

			t.Logf("成功检测到窗口无法响应，错误信息: %v", err)
			return
		}

		time.Sleep(100 * time.Millisecond)
	}

	t.Fatal("GUI 窗口已经阻塞，但未能检测到响应异常")
}


// TestGetProcessRespondingStatusRepeatedCalls 验证重复枚举不会持续创建 Windows 回调。
func TestGetProcessRespondingStatusRepeatedCalls(t *testing.T) {
	cmd := startTestProcess(t)
	pid := uint32(cmd.Process.Pid)

	// Windows Go callback slots 数量有限。调用次数超过常见上限，
	// 可覆盖此前每次调用 NewCallback 最终耗尽回调资源的问题。
	for i := 0; i < 1200; i++ {
		result, err := GetProcessRespondingStatus(pid)
		if err != nil {
			t.Fatalf("第 %d 次检测失败: %v", i+1, err)
		}
		if result != nil {
			t.Fatalf("无可见窗口的测试进程在第 %d 次检测时应返回 nil", i+1)
		}
	}
}

// TestGetProcessRespondingStatusConcurrent 验证并发枚举使用各自独立的上下文。
func TestGetProcessRespondingStatusConcurrent(t *testing.T) {
	cmd := startTestProcess(t)
	pid := uint32(cmd.Process.Pid)

	const (
		workerCount = 32
		callsPerWorker = 10
	)

	var wg sync.WaitGroup
	errs := make(chan error, workerCount*callsPerWorker)

	for worker := 0; worker < workerCount; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for i := 0; i < callsPerWorker; i++ {
				result, err := GetProcessRespondingStatus(pid)
				if err != nil {
					errs <- fmt.Errorf("窗口响应检测失败: %w", err)
					return
				}
				if result != nil {
					errs <- fmt.Errorf("无可见窗口的测试进程应返回 nil")
					return
				}
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
	}
}
