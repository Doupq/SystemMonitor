# SystemMonitor

SystemMonitor 是一个基于 **Go + Wails v3 + Vue 3 + TypeScript** 的桌面系统监控项目。当前以 Windows 为首要开发和运行平台，后端负责系统信息采集与计算，前端通过 Wails 绑定调用 Go 服务。

> 当前已接入网络监控服务；进程监控后端正在完善中，进程监控前端尚未接入。非 Windows 平台目前提供明确的暂不支持实现，不代表已具备跨平台采集能力。

## 当前功能

### 已接入前端
- 网络接口列表与接口启用状态。
- 所有接口的实时上传、下载速率汇总。
- 单个接口的实时上传/下载速率和累计流量。
- 接口索引、MAC 地址、MTU、接口 Flags。
- 页面每 1.5 秒自动刷新，并支持手动刷新和错误提示。

### 已有后端能力
- 网络接口元数据与流量计数采集。
- 网络速率计算，上传与下载计数器独立处理回退。
- 网络监控器生命周期管理及关闭时的快照清理。
- Windows 进程基本信息、CPU 时间采样、CPU 使用率计算、内存占比计算。
- Windows 进程挂起状态和 GUI 窗口响应状态的异步检测与缓存。
- ProcessService 和 NetworkService 的 Wails 服务封装。

### 尚未完成
- 进程监控前端页面及交互。
- 系统整体 CPU、内存、磁盘等资源监控的完整采集、服务和前端展示链路。
- 进程搜索、排序、筛选及详情等前端功能。
- macOS、Linux 等平台的原生采集实现。

## 技术栈

| 层级 | 技术 |
|---|---|
| 桌面应用 | Wails v3.1.0 |
| 后端 | Go 1.26.0 |
| 系统信息 | gopsutil/v4、Windows API、x/sys/windows |
| 前端 | Vue 3、TypeScript、Vite |
| 运行时绑定 | Wails v3 TypeScript bindings |

## 环境要求

- Windows 10/11（当前主要开发和验证环境）
- Go 1.26.0
- Node.js 与 npm
- Wails v3 CLI（与项目使用的 Wails v3 版本匹配）
- Microsoft Edge WebView2 Runtime

详细安装步骤见 [开发环境与运行指南](docs/DEVELOPMENT.md)。

## 快速开始

在项目根目录执行：

```powershell
# 安装 Go 依赖
go mod download

# 安装前端依赖
Set-Location .\frontend
npm install
npm run build
Set-Location ..

# 启动 Wails 开发模式
wails3 dev
```

开发模式会使用 Wails 配置启动桌面应用。前端依赖安装和构建命令必须在 `frontend` 目录执行。

## 常用验证命令

在项目根目录执行：

```powershell
go test -count=1 ./...
go build .
go build ./internal/...
```

前端构建：

```powershell
Set-Location .\frontend
npm run build
Set-Location ..
```

## 项目结构

```text
SystemMonitor/
├─ main.go                         # Wails 应用入口、服务注册与窗口创建
├─ processservice*.go              # 进程监控 Wails 服务及平台适配
├─ networkservice*.go              # 网络监控 Wails 服务及平台适配
├─ internal/
│  ├─ model/                       # 前后端共享的数据模型
│  ├─ monitor/                     # 监控编排、采样快照与计算逻辑
│  └─ platform/windows/            # Windows 原生采集实现
├─ frontend/
│  ├─ src/                         # Vue 页面
│  └─ bindings/                    # Wails 生成的 TypeScript 绑定
└─ docs/
   ├─ PROJECT_PLAN.md              # 项目规划与进度
   ├─ DEVELOPMENT.md               # 开发环境与运行指南
   └─ ARCHITECTURE.md              # 架构与数据流
```

## 文档

- [项目规划与开发进度](docs/PROJECT_PLAN.md)
- [开发环境与运行指南](docs/DEVELOPMENT.md)
- [架构与数据流](docs/ARCHITECTURE.md)

## 开发约定

- 当前以 Windows 为主平台；其他平台的 stub 只用于保持接口和构建兼容。
- 修改 Go 文件后运行 gofmt，并执行相关测试。
- 修改 Go 服务方法或模型后，按需重新生成前端绑定：`wails3 generate bindings -ts`。
- 绑定文件属于生成产物，避免手工修改。
- 不要将 `frontend/node_modules`、`frontend/dist` 或构建生成的 `.exe` 提交到仓库。
