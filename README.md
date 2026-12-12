# 提示词工程 (PromptStudio)

基于 Go + Windows WebView2 构建的轻量级本地提示词管理桌面应用，支持单文件运行、自动持久化、回收站、分类筛选、置顶、拖拽排序与 JSON 导入导出。

## 功能特性

- 单文件桌面应用：内嵌前端界面与图标资源，零外部依赖（依托系统 Edge WebView2 运行）。
- 本地 JSON 存储：数据文件 `prompts_data.json` 与回收站 `prompts_trash.json` 紧邻可执行文件保存，适配云盘同步目录，写入采用原子替换策略。
- 提示词管理：新建、编辑、置顶、分类筛选、全文检索、拖拽排序、一键复制、回收站复原与永久删除、JSON 批量导入和带时间戳备份导出。
- 严格单实例运行：通过 Windows 命名互斥体 `Local\PromptStudio_SingleInstance_Mutex_v1` 防止重复启动；二次打开时自动将已有窗口恢复并置前。

## 单实例双开问题修复说明

原编译版本使用 `golang.org/x/sys@v0.0.0-20210218145245-beda7e5e158e`，该旧版本的 `windows.CreateMutex` 封装仅在返回句柄为 `0` 时读取 `GetLastError()`。由于 Win32 `CreateMutexW` 在互斥体已存在时仍会返回非零句柄并设置 `ERROR_ALREADY_EXISTS (183)`，旧封装会丢弃该错误码并返回 `(handle, nil)`，导致 `errors.Is(err, windows.ERROR_ALREADY_EXISTS)` 始终为 `false`，从而允许重复打开多个窗口。

当前版本已做双重修复：
1. 升级 `golang.org/x/sys` 至新版。
2. 在 `single_instance_windows.go` 中直接调用 `kernel32.dll` 的 `CreateMutexW` 并检查返回的 `lastErr` 是否为 `windows.ERROR_ALREADY_EXISTS`，同时增强二次启动时已有窗口的恢复与置前逻辑。

## 目录结构

- `main.go`：程序入口与 WebView2 JS/Go 桥接绑定
- `store.go`：提示词与回收站数据模型及原子持久化
- `single_instance_windows.go`：Windows 单实例互斥锁与已有窗口唤醒
- `win_utils_windows.go`：窗口图标设置与 Win32 剪贴板写入
- `ui.html`：内嵌前端界面
- `assets/提示词工程图标.ico`：应用图标
- `main_test.go`：单实例锁与存储逻辑单元测试
- `build.ps1`：Windows amd64 一键打包脚本

## 构建与测试

需要 Go 1.22+（Windows）：

```powershell
# 运行单元测试
go test -v ./...

# 打包带图标的单文件可执行程序
.\build.ps1
```
