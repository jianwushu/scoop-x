# Scoop-X — Scoop 可视化桌面工具设计方案

## 一、项目概述

**Scoop-X** 是一个基于 [Scoop](https://scoop.sh/) 的 Windows 包管理可视化桌面工具。采用 Wails v2 构建，前端 Vue 3 + Tailwind CSS，后端 Go，追求小而美的设计风格。

### 核心理念
- **小**：打包体积小、启动快、资源占用低
- **美**：现代极简 UI、圆角毛玻璃、淡色调、类 macOS 体验
- **全**：覆盖 Scoop 全部核心功能

---

## 二、技术架构

```mermaid
graph TB
    subgraph Frontend[前端 - Vue 3 + Vite + Tailwind CSS]
        UI[用户界面]
        Router[Vue Router]
        Store[Pinia 状态管理]
        API[调用后端绑定]
    end

    subgraph Backend[后端 - Go + Wails v2]
        App[App 主结构 - 绑定到前端]
        Services[服务层]
        ScoopCLI[Scoop CLI 封装]
        Manifest[Manifest 解析器]
        History[历史记录]
        Config[配置管理]
    end

    subgraph External[外部依赖]
        ScoopBin[scoop.exe]
        Buckets[JSON Bucket 仓库]
    end

    UI --> Router
    Router --> Store
    Store --> API
    API --> App
    App --> Services
    Services --> ScoopCLI
    Services --> Manifest
    Services --> History
    Services --> Config
    ScoopCLI --> ScoopBin
    Manifest --> Buckets
```

---

## 三、功能模块设计

### 3.1 首页仪表盘 (Dashboard)

| 指标 | 说明 |
|------|------|
| 已安装软件数 | 统计 scoop list 的数量 |
| 可更新数量 | scoop status 中需要更新的数量 |
| Bucket 数量 | 已添加的 bucket 数量 |
| 最近操作 | 最近 5 条安装/更新记录 |
| 快捷入口 | 搜索、更新全部、Bucket 管理 |

### 3.2 搜索与浏览 (Explore)

- 从所有已添加 bucket 中搜索软件
- 支持关键词模糊搜索（基于 manifest 的 name、description、version）
- 显示软件卡片：名称、版本、描述、bucket 来源
- 点击进入详情页

### 3.3 软件详情页 (Package Detail)

- 基本信息：名称、版本、描述、官网链接、License
- 安装状态：已安装 / 可更新 / 未安装
- 操作按钮：安装 / 卸载 / 更新 / 切换版本
- 安装进度实时显示（通过 Wails Events 推送）

### 3.4 已安装管理 (Installed)

- 列表展示所有已安装软件
- 支持搜索、排序（名称、安装时间、版本）
- 批量操作：批量更新、批量卸载
- 状态标识：最新 / 可更新 / 持久化

### 3.5 Bucket 管理 (Buckets)

- 显示已添加的 bucket 列表及描述
- 添加官方/第三方 bucket
- 移除 bucket
- 查看 bucket 内的软件列表

### 3.6 安装历史 (History)

- 记录所有操作：安装、卸载、更新、bucket 变更
- 时间线展示
- 支持筛选和搜索

### 3.7 设置 (Settings)

- Scoop 安装路径配置
- 代理设置
- 主题切换（预留）
- 自动更新检查开关
- 关于页面

---

## 四、项目目录结构

```
scoop-x/
├── build/                      # Wails 构建配置
│   └── appicon.png
├── frontend/                   # 前端 Vue 3 项目
│   ├── src/
│   │   ├── assets/            # 静态资源
│   │   │   └── styles/        # 全局样式 + Tailwind
│   │   ├── components/        # 通用组件
│   │   │   ├── layout/        # 布局组件
│   │   │   │   ├── Sidebar.vue
│   │   │   │   ├── TitleBar.vue
│   │   │   │   └── MainLayout.vue
│   │   │   ├── common/        # 通用组件
│   │   │   │   ├── PackageCard.vue
│   │   │   │   ├── SearchBar.vue
│   │   │   │   ├── StatusBadge.vue
│   │   │   │   ├── GlassPanel.vue
│   │   │   │   └── ProgressBar.vue
│   │   │   └── icons/         # SVG 图标组件
│   │   ├── views/             # 页面视图
│   │   │   ├── Dashboard.vue
│   │   │   ├── Explore.vue
│   │   │   ├── PackageDetail.vue
│   │   │   ├── Installed.vue
│   │   │   ├── Buckets.vue
│   │   │   ├── History.vue
│   │   │   └── Settings.vue
│   │   ├── stores/            # Pinia 状态管理
│   │   │   ├── packages.ts
│   │   │   ├── buckets.ts
│   │   │   └── app.ts
│   │   ├── composables/       # 组合式函数
│   │   ├── router/            # Vue Router
│   │   ├── lib/               # Wails 自动生成的绑定
│   │   ├── App.vue
│   │   └── main.ts
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   └── tsconfig.json
├── internal/                   # Go 内部包
│   ├── scoop/                 # Scoop CLI 封装
│   │   ├── client.go          # 执行 scoop 命令
│   │   ├── list.go            # 列出已安装
│   │   ├── search.go          # 搜索软件
│   │   ├── install.go         # 安装/卸载/更新
│   │   ├── bucket.go          # Bucket 管理
│   │   └── status.go          # 状态查询
│   ├── manifest/              # JSON Manifest 解析
│   │   ├── parser.go
│   │   └── types.go
│   ├── history/               # 历史记录
│   │   ├── store.go
│   │   └── types.go
│   └── config/                # 配置管理
│       └── config.go
├── app.go                     # Wails App 主结构 - 绑定方法
├── main.go                    # 程序入口
├── wails.json                 # Wails 配置
├── go.mod
└── go.sum
```

---

## 五、Go 后端服务设计

### 5.1 核心绑定方法（暴露给前端）

```go
// App 结构体绑定到前端的方法
type App struct {
    ctx        context.Context
    scoop      *scoop.Client
    history    *history.Store
    config     *config.Config
}

// 包管理
func (a *App) SearchPackages(keyword string) ([]Package, error)
func (a *App) GetPackageInfo(name string) (*PackageDetail, error)
func (a *App) InstallPackage(name string) error           // 通过 Events 推送进度
func (a *App) UninstallPackage(name string) error
func (a *App) UpdatePackage(name string) error
func (a *App) UpdateAll() error
func (a *App) GetInstalledPackages() ([]Package, error)
func (a *App) GetUpdatablePackages() ([]Package, error)

// Bucket 管理
func (a *App) ListBuckets() ([]Bucket, error)
func (a *App) AddBucket(name, repo string) error
func (a *App) RemoveBucket(name string) error
func (a *App) GetBucketPackages(bucket string) ([]Package, error)

// 历史记录
func (a *App) GetHistory(page, size int) (*HistoryPage, error)

// 仪表盘
func (a *App) GetDashboardStats() (*DashboardStats, error)

// 配置
func (a *App) GetConfig() (*AppConfig, error)
func (a *App) SaveConfig(cfg *AppConfig) error

// 系统
func (a *App) CheckScoopInstalled() (bool, string, error)
func (a *App) GetScoopVersion() (string, error)
```

### 5.2 Scoop CLI 封装策略

通过 `os/exec` 调用 `scoop.exe` 命令，解析 stdout 输出：

| Scoop 命令 | 用途 | 解析方式 |
|------------|------|----------|
| `scoop list` | 已安装列表 | 解析表格输出 |
| `scoop search <keyword>` | 搜索 | 解析表格输出 |
| `scoop info <app>` | 软件详情 | 解析文本输出 |
| `scoop install <app>` | 安装 | 实时流式输出 → Events |
| `scoop uninstall <app>` | 卸载 | 实时流式输出 → Events |
| `scoop update <app>` | 更新单个 | 实时流式输出 → Events |
| `scoop update *` | 更新全部 | 实时流式输出 → Events |
| `scoop status` | 检查可更新 | 解析表格输出 |
| `scoop bucket list` | Bucket 列表 | 解析表格输出 |
| `scoop bucket add <name>` | 添加 Bucket | 简单执行 |
| `scoop bucket rm <name>` | 移除 Bucket | 简单执行 |

**补充**：除了 CLI 解析，还可直接读取 Scoop 的本地 JSON 文件：
- `%USERPROFILE%\scoop\apps\` — 已安装应用 manifest
- `%USERPROFILE%\scoop\buckets\` — Bucket 仓库

---

## 六、UI 设计规范

### 6.1 设计语言

| 元素 | 规范 |
|------|------|
| 圆角 | 12px ~ 16px |
| 背景 | 半透明白/毛玻璃 backdrop-blur |
| 主色调 | 蓝紫渐变 (#667eea → #764ba2) |
| 文字色 | 深灰 #1a1a2e / 浅灰 #6b7280 |
| 字体 | Inter / system-ui |
| 阴影 | 柔和投影 shadow-sm / shadow-md |
| 间距 | 8px 网格系统 |
| 动效 | 平滑过渡 transition-all duration-200 |

### 6.2 页面布局

```mermaid
graph LR
    subgraph Window[应用窗口 1000x700]
        subgraph Sidebar[侧边栏 200px]
            Logo[Scoop-X Logo]
            NavDash[🏠 首页]
            NavExplore[🔍 探索]
            NavInstalled[📦 已安装]
            NavBuckets[🗂️ Buckets]
            NavHistory[📋 历史]
            NavSettings[⚙️ 设置]
        end
        subgraph Main[主内容区]
            TitleBar[自定义标题栏]
            Content[路由视图]
        end
    end
```

### 6.3 核心组件

- **GlassPanel** — 毛玻璃面板组件，作为所有卡片的容器
- **PackageCard** — 软件卡片，显示图标、名称、版本、描述、状态
- **SearchBar** — 搜索栏，带圆角和阴影
- **StatusBadge** — 状态标签（已安装/可更新/未安装）
- **ProgressBar** — 安装进度条（带动画）
- **TitleBar** — 自定义标题栏（Wails frameless window）

---

## 七、开发步骤

### Phase 1：项目初始化
1. 安装 Wails CLI 和依赖（Go、Node.js、npm）
2. 使用 `wails init` 创建项目骨架
3. 配置 Vue 3 + Tailwind CSS + Vue Router + Pinia
4. 设计并实现基础布局（侧边栏 + 主内容区 + 自定义标题栏）

### Phase 2：后端核心服务
5. 实现 Scoop CLI 封装层（internal/scoop/）
6. 实现 Manifest JSON 解析器（internal/manifest/）
7. 实现 App 绑定方法（app.go）
8. 实现安装/更新进度推送（Wails Events）

### Phase 3：前端页面开发
9. Dashboard 仪表盘页面
10. Explore 搜索浏览页面
11. Package Detail 软件详情页
12. Installed 已安装管理页面
13. Buckets 管理页面
14. History 历史记录页面
15. Settings 设置页面

### Phase 4：完善与优化
16. 错误处理与 loading 状态
17. 空状态与引导提示
18. 动画与过渡效果
19. 自定义标题栏与窗口控制
20. 测试与打包发布

---

## 八、依赖清单

### Go 后端
- `github.com/wailsapp/wails/v2` — Wails v2 框架
- 标准库 `os/exec` — 执行 CLI 命令
- 标准库 `encoding/json` — JSON 解析
- 标准库 `os` — 文件读写

### 前端
- `vue` 3.x + `vue-router` + `pinia`
- `tailwindcss` 3.x + `@tailwindcss/forms`
- `@heroicons/vue` 或 `lucide-vue-next` — 图标
- `vue3-toastify` — 通知提示
