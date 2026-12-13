<div align="center">

<img src="docs/images/logo.png" width="96" height="96" alt="AI Prompt Manager Logo" />

# 提示词工程 · AI Prompt Manager

**轻量级 Windows 本地 AI 提示词管理桌面应用**

Go + Edge WebView2 · 单文件运行 · 液态玻璃界面 · 离线优先 · 适配云盘同步

[![Latest Release](https://img.shields.io/github/v/release/qiyue9400/ai-prompt-manager?style=flat-square&label=Release)](https://github.com/qiyue9400/ai-prompt-manager/releases/latest)
[![Go Version](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%20x64-0078D6?style=flat-square&logo=windows&logoColor=white)](#下载与使用)
[![Runtime](https://img.shields.io/badge/UI-Edge%20WebView2-0078D7?style=flat-square)](#核心特性)
[![Binary](https://img.shields.io/badge/Single%20Binary-~2.9%20MB-2EA44F?style=flat-square)](#下载与使用)
[![Storage](https://img.shields.io/badge/Storage-Local%20JSON-F59E0B?style=flat-square)](#数据存储与云盘同步)

</div>

---

## 下载与使用

前往 [Releases 页面](https://github.com/qiyue9400/ai-prompt-manager/releases/latest) 下载最新 Windows 单文件可执行程序（或直接下载 [AI-Prompt-Manager-v1.0.0-win-x64.exe](https://github.com/qiyue9400/ai-prompt-manager/releases/download/v1.0.0/AI-Prompt-Manager-v1.0.0-win-x64.exe)），双击即可使用，无需安装或配置 Go 环境。

- 适用系统：Windows 10 / 11（自带或已安装 Microsoft Edge WebView2 Runtime）
- 首次运行会在 `.exe` 同级目录自动创建 `prompts_data.json` 保存提示词数据，可自由重命名程序文件并放进云盘目录同步。

---

## 界面预览

### 主界面：分类筛选、全文搜索、置顶与一键复制

<p align="center">
  <img src="docs/images/preview-main.png" alt="提示词工程主界面预览" width="100%" />
</p>

### 详情编辑与回收站管理

| 提示词编辑与分类管理 | 回收站复原与永久清理 |
| :---: | :---: |
| <img src="docs/images/preview-editor.png" alt="提示词编辑弹窗预览" width="100%" /> | <img src="docs/images/preview-trash.png" alt="回收站界面预览" width="100%" /> |

---

## 核心特性

- **单文件即开即用**：基于 Go + Windows Edge WebView2 构建，前端界面与图标全部内嵌进单个约 2.9 MB 的 `.exe` 中，无需安装 Electron 或额外运行时。
- **高效提示词管理**：支持新建、编辑、置顶、分类胶囊筛选、实时检索（`Ctrl + F`）、拖拽或方向键调整排序、单点按钮一键复制全文到系统剪贴板。
- **安全回收站机制**：删除的提示词先进入回收站并记录删除时间，支持一键复原、单条永久删除或清空回收站，避免误删损失。
- **本地优先与云盘同步**：所有数据以可读 JSON 保存在可执行文件同级目录，方便直接放进 Google Drive、OneDrive、坚果云或 iCloud 目录跨设备同步。
- **可靠单实例运行**：启动时通过 Windows 命名互斥体 `Local\PromptStudio_SingleInstance_Mutex_v1` 校验；重复打开时自动将已运行的窗口恢复并置前，避免多开导致写入冲突。
- **JSON 批量导入与备份**：支持从 JSON 文件批量导入提示词，也可一键导出带时间戳的完整备份文件。

---

## 快捷操作

| 快捷键 / 操作 | 功能说明 |
| --- | --- |
| `Ctrl + F` | 快速聚焦搜索框，按标题或分类筛选 |
| `Ctrl + S` | 在编辑弹窗中立即保存当前提示词 |
| `Esc` | 关闭当前编辑弹窗、回收站或确认态 |
| 拖拽左侧手柄 / `↑` `↓` | 自由调整提示词展示顺序并实时持久化 |
| 点击右侧「复制」 | 直接调用 Win32 剪贴板写入完整提示词文本 |

---

## 数据存储与云盘同步

程序启动后自动定位可执行文件所在目录，并将数据文件保存在同级目录下：

- `prompts_data.json`：提示词主数据
- `prompts_trash.json`：回收站暂存数据
- `prompts_backup_YYYYMMDD_HHMMSS.json`：手动导出的时间戳备份

写入采用「临时文件 `.tmp` + 原子替换」策略，并对 Windows 同步盘短暂文件占用做了降级回写处理，降低云盘同步过程中的损坏风险。

---

## 目录结构

```text
.
├── main.go                     # 程序入口与 WebView2 JS/Go 桥接绑定
├── store.go                    # 提示词与回收站数据模型及原子持久化
├── single_instance_windows.go  # Windows 单实例互斥锁与已有窗口唤醒
├── win_utils_windows.go        # 窗口图标加载与 Win32 剪贴板写入
├── ui.html                     # 内嵌液态玻璃前端界面
├── main_test.go                # 单实例锁与存储逻辑单元测试
├── build.ps1                   # Windows amd64 一键打包脚本
├── assets/
│   └── 提示词工程图标.ico        # 应用图标资源
└── docs/
    └── images/                 # README 展示图标与界面截图
```

---

## 构建与测试

环境要求：Windows 10/11（自带或已安装 Microsoft Edge WebView2 Runtime）、Go 1.22+。

```powershell
# 运行单元测试（覆盖单实例互斥锁、CRUD、回收站、排序与备份）
go test -v ./...

# 打包带图标的单文件可执行程序（输出 提示词工程.exe）
.\build.ps1
```

---

## 技术细节：Windows 单实例锁

早期版本因依赖旧版 `golang.org/x/sys`，其 `windows.CreateMutex` 封装仅在返回句柄为 `0` 时读取 `GetLastError()`，导致已存在互斥体时返回的 `ERROR_ALREADY_EXISTS (183)` 被忽略，从而出现可双开的问题。

当前版本做了双重保障：
1. 升级 `golang.org/x/sys` 至新版；
2. 在 `single_instance_windows.go` 中直接调用 `kernel32.dll` 的 `CreateMutexW` 并检查原始 `lastErr` 是否匹配 `windows.ERROR_ALREADY_EXISTS`，命中时立即释放句柄并唤醒已有窗口。
