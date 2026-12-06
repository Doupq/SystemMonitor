# 开发环境与运行指南

本文档以 Windows 10/11、PowerShell 和当前仓库配置为准。

## 1. 环境清单

| 工具 | 版本 / 要求 | 用途 |
|---|---|---|
| Windows | Windows 10/11 | 当前主要开发与实机验证平台 |
| Git | 可用的近期版本 | 获取代码、分支与版本管理 |
| Go | 1.26.0 | 后端编译和测试（见 go.mod） |
| Node.js | 与当前 Vite 8 工具链兼容的版本 | 前端依赖和构建 |
| npm | 随 Node.js 安装 | 前端包管理 |
| Wails CLI | Wails v3 CLI | 开发模式、绑定生成和桌面构建 |
| WebView2 Runtime | 已安装 | Windows 桌面 WebView |

建议先在 PowerShell 检查安装：

```powershell
git --version
go version
node --version
npm --version
wails3 version
```

如果 `wails3 version` 不可用，检查 Wails v3 CLI 是否安装并已加入 PATH。CLI 的安装方式和要求请以 Wails v3 官方文档为准：https://v3.wails.io/

## 2. 获取项目

```powershell
git clone https://github.com/Doupq/SystemMonitor.git
Set-Location .\SystemMonitor
```

如果本地已有项目：

```powershell
Set-Location E:\code\SystemMonitor
git checkout main
git pull origin main
```

## 3. 安装依赖

在项目根目录安装 Go 模块：

```powershell
go mod download
```

前端依赖必须在 `frontend` 目录安装：

```powershell
Set-Location .\frontend
npm install
```

安装完成后可以执行前端生产构建：

```powershell
npm run build
```

该脚本会先运行 `vue-tsc` 类型检查，再运行 Vite 生产构建。

返回项目根目录：

```powershell
Set-Location ..
```

## 4. 生成 Wails TypeScript 绑定

当 Go 服务方法或共享模型发生变化时，在项目根目录执行：

```powershell
wails3 generate bindings -ts
```

生成文件位于 `frontend/bindings`。这些文件是生成产物，正常情况下不要手工编辑；应修改 Go 服务或模型后重新生成。

## 5. 启动开发模式

确认前端依赖已安装，在项目根目录执行：

```powershell
wails3 dev
```

Wails 会启动开发环境并运行桌面窗口。Windows 下应用窗口使用 WebView2。

## 6. 测试与构建

在项目根目录执行 Go 测试：

```powershell
go test -count=1 .
go test -count=1 ./internal/monitor
go test -count=1 ./internal/platform/windows
go test -count=1 ./...
```

需要重点重复验证某类测试时，例如：

```powershell
go test -count=20 ./internal/monitor -run "^TestNetworkRate"
go test -count=20 . -run "^TestNetworkService"
```

构建 Go 项目：

```powershell
go build .
go build ./internal/...
```

构建前端：

```powershell
Set-Location .\frontend
npm run build
Set-Location ..
```

如需生成桌面发布构建，使用 Wails v3 CLI：

```powershell
wails3 build
```

## 7. 常见注意事项

- 不要在项目根目录运行 `npm install`；前端的 `package.json` 位于 `frontend`。
- 运行 `wails3 dev` 前，确保前端依赖已经安装。
- 修改 Go 服务或模型后，检查是否需要重新生成 TypeScript bindings。
- 如果 Windows 桌面窗口无法创建，检查 WebView2 Runtime 是否安装正常。
- Go 测试和构建应在项目根目录执行。
- `.gitignore` 已忽略 `frontend/node_modules`、`frontend/dist` 和 `.exe` 等生成内容；不要强制添加这些构建产物。
- 非 Windows 平台的进程和网络服务目前返回暂不支持错误；跨平台编译通过不代表已实现该平台的系统采集。

## 8. 推荐开发闭环

1. 从最新 `main` 创建独立功能分支。
2. 先检查现有实现与相关测试，再确定修改范围。
3. 修改代码并运行 gofmt（Go 文件）。
4. 执行相关单元测试，再执行 `go test -count=1 ./...`。
5. 执行 `go build .`、`go build ./internal/...`。
6. 如果修改前端，执行 `npm run build`。
7. 如果修改服务或模型，执行 `wails3 generate bindings -ts` 并检查生成差异。
8. 提交 PR，进行本地实机验证后再合并。
