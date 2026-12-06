# 架构与数据流

## 1. 总体结构

SystemMonitor 使用分层结构：

```text
Vue 3 页面（frontend/src）
        │
        │ Wails 生成的 TypeScript bindings
        ▼
Go Wails Service（ProcessService / NetworkService）
        │
        ▼
Monitor（采集编排、状态、快照和计算）
        │
        ▼
Platform Adapter（当前主要为 Windows）
        │
        ▼
Windows API / gopsutil
```

共享数据模型位于 `internal/model`，用于约束后端服务返回给前端的数据结构。

## 2. 主要目录与职责

### 根目录

- `main.go`：创建 Wails 应用、注册服务、嵌入前端构建资源并创建主窗口。
- `processservice*.go`：进程监控 Wails 服务及按操作系统选择的实现。
- `networkservice*.go`：网络监控 Wails 服务及按操作系统选择的实现。
- `greetservice.go`：项目初始模板保留的问候服务。

### internal/model

定义跨层传递的数据结构，例如：

- `ProcessInfo`：进程基本信息、CPU/内存数据和可选状态字段。
- `ProcessCPUSample`：进程累计 CPU 时间采样。
- `NetworkInfo`：接口元数据、累计流量计数和实时速率。
- CPU、内存、磁盘和系统相关模型。

模型字段通过 JSON 标签映射到前端数据字段。

### internal/monitor

监控编排与计算逻辑，不直接承担页面展示：

- `ProcessMonitor`：组织 Windows 进程基本信息、CPU 样本、内存占比和进程状态更新。
- `ProcessCPUCalculator`：使用进程相邻采样的累计 CPU 时间差计算 CPU 百分比，并以 PID 和创建时间识别进程身份。
- `ProcessStatusMonitor`：管理挂起状态和窗口响应检测的任务队列、worker 与缓存。
- `NetworkMonitor`：调用网络采集函数并将原始接口计数交给速率计算器。
- `NetworkRateCalculator`：保存每个接口的前次计数和采样时间，计算字节/秒。

### internal/platform/windows

Windows 平台采集实现：

- 进程基本信息与进程创建时间。
- 进程累计 CPU 时间样本。
- 进程挂起状态与可见窗口响应状态。
- 网络接口累计流量与接口元数据。

平台 API 和系统库错误在这一层向上返回，再由 monitor/service 增加上下文。

### frontend

- `frontend/src/App.vue`：当前网络监控仪表盘。
- `frontend/bindings`：由 Wails 生成的 TypeScript 服务调用与模型定义。

当前 App.vue 调用 NetworkService；进程监控前端尚未接入。

## 3. 服务生命周期

ProcessService 和 NetworkService 都遵循 Wails 服务生命周期：

1. Wails 调用 `ServiceStartup`。
2. 服务创建对应平台的 monitor。
3. 前端通过生成绑定调用服务方法。
4. 服务检查自身是否已启动或关闭，再委托 monitor 执行采集。
5. Wails 关闭服务时调用 `ServiceShutdown`，关闭 monitor 并释放内部资源。

服务使用互斥锁保护 monitor 指针和生命周期状态。关闭操作具备幂等保护；关闭后不再接受新的查询。

## 4. 网络数据流

```text
Windows gopsutil
  ├─ 接口累计计数（IOCounters）
  └─ 接口元数据（Interfaces）
          │
          ▼
windows.GetNetworkInfo
  └─ 按接口名称合并，保留无流量接口和无法匹配元数据的计数项
          │
          ▼
NetworkMonitor.GetNetworkInfo
          │
          ▼
NetworkRateCalculator.Update
  ├─ 按接口保存上次上传/下载计数
  ├─ 按实际采样间隔计算字节/秒
  ├─ 上传与下载计数器分别检测回退
  └─ 清理本轮未出现接口的旧快照
          │
          ▼
NetworkService.GetNetworkInfo
          │
          ▼
Vue App.vue（1.5 秒轮询）
```

第一次采样用于建立基线，因此速率为 0。若单个方向的累计计数器回退，该方向本轮速率为 0 并更新基线，另一个方向仍可独立计算。

## 5. 进程数据流

```text
Windows process enumeration
  ├─ 基本信息、RSS、创建时间
  └─ 累计 CPU 时间样本
          │
          ▼
ProcessMonitor.GetProcessInfo
  ├─ ProcessCPUCalculator：计算 CPU 使用率
  ├─ windows.GetMemoryInfo + UpdateProcessMemoryPercent
  └─ ProcessStatusMonitor：异步更新挂起/窗口响应状态
          │
          ▼
ProcessService.GetProcessInfo
          │
          ▼
Wails TypeScript binding（前端页面待开发）
```

CPU 使用率依赖两次有效采样；首次采样只建立基线。PID 与创建时间共同用于识别进程，避免 PID 被系统复用时将不同进程的 CPU 时间混算。内存百分比基于进程 RSS 与系统物理内存总量。

进程状态检测使用后台 worker 和任务队列，避免把所有耗时状态检测都串行阻塞在基础进程枚举流程中。状态字段允许未知值；没有可靠检测结果时不应将其误报为确定状态。

## 6. 平台适配

当前平台实现文件使用 Go build tags 区分 Windows 与非 Windows：

- Windows：调用 `internal/platform/windows` 的实际实现。
- 非 Windows：服务层返回 unsupported monitor，查询时返回暂不支持错误。

因此，非 Windows 当前仅维持公共服务接口和构建兼容，不应描述为已支持 macOS/Linux 系统监控。

## 7. 并发与资源管理原则

- 计算器内部使用锁保护快照数据。
- 监控器在采集和关闭之间定义明确的锁语义，避免关闭时仍有采集操作运行。
- ProcessStatusMonitor 使用固定数量 worker、停止信号和 WaitGroup 管理后台任务。
- 服务关闭时先阻止新的请求，再关闭底层 monitor。
- 时间差、计数器回退、PID 复用、重复采样和接口上下线均应通过测试覆盖。
