# Scoop-X

<div align="center">

**基于 Scoop 的 Windows 现代化图形包管理器**

[![Wails](https://img.shields.io/badge/Built_with-Wails-blue)](https://wails.io)
[![Vue](https://img.shields.io/badge/Frontend-Vue_3-green)](https://vuejs.org)
[![Go](https://img.shields.io/badge/Backend-Go-cyan)](https://golang.org)

</div>

## 📖 简介

Scoop-X 是一个现代化的桌面应用，为 Windows 命令行包管理器 [Scoop](https://scoop.sh/) 提供图形化界面。基于 Wails v2 构建，前端使用 Vue 3 + TypeScript，后端使用 Go，追求小而美的设计理念。

## ✨ 功能特性

- **📊 仪表盘** - 总览已安装软件、可更新数量及最近操作记录
- **🔍 探索** - 从所有 Scoop Bucket 中搜索和浏览软件包
- **📦 已安装** - 管理已安装的软件包，支持搜索、排序和批量操作
- **🪣 Bucket 管理** - 添加、移除和管理 Scoop Bucket
- **📝 历史记录** - 追踪所有安装、更新和卸载操作
- **⚙️ 设置** - 配置 Scoop 路径、代理设置和偏好选项

## 🛠️ 技术栈

| 层级 | 技术 |
|------|------|
| **前端** | Vue 3、TypeScript、Vite、Tailwind CSS、Pinia |
| **后端** | Go、Wails v2 |
| **包管理器** | Scoop |

## 📁 项目结构

```
scoop-x/
├── build/                      # Wails 构建配置
│   ├── appicon.png
│   └── windows/               # Windows 相关资源
├── frontend/                   # Vue 3 前端
│   ├── src/
│   │   ├── assets/           # 静态资源（字体、图片）
│   │   ├── components/       # 可复用组件
│   │   │   └── layout/       # 布局组件（侧边栏、标题栏）
│   │   ├── views/            # 页面视图
│   │   │   ├── Dashboard.vue     # 仪表盘
│   │   │   ├── Explore.vue       # 探索/搜索
│   │   │   ├── Installed.vue     # 已安装管理
│   │   │   ├── Buckets.vue       # Bucket 管理
│   │   │   ├── History.vue       # 历史记录
│   │   │   ├── Settings.vue      # 设置
│   │   │   └── PackageDetail.vue # 软件详情
│   │   ├── stores/           # Pinia 状态管理
│   │   ├── router/           # Vue Router 路由配置
│   │   └── wailsjs/          # Wails 自动生成的绑定
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   └── tailwind.config.js
├── internal/                   # Go 内部包
│   ├── scoop/                # Scoop CLI 封装
│   │   ├── client.go         # 执行 scoop 命令
│   │   ├── list.go           # 列出已安装软件
│   │   ├── search.go         # 搜索软件包
│   │   ├── package.go        # 软件包操作
│   │   └── bucket.go         # Bucket 管理
│   ├── cache/                # 磁盘缓存实现
│   ├── config/               # 配置管理
│   └── history/              # 操作历史记录
├── app.go                    # App 主结构体（Wails 绑定方法）
├── main.go                   # 程序入口
├── wails.json                # Wails 配置文件
├── go.mod
└── go.sum
```

## 🚀 快速开始

### 环境要求

- [Go](https://golang.org/dl/) 1.21 或更高版本
- [Node.js](https://nodejs.org/) 18 或更高版本
- [pnpm](https://pnpm.io/)（推荐）或 npm
- Windows 系统已安装 [Scoop](https://scoop.sh/)
- [Wails CLI](https://wails.io/docs/gettingstarted/installation)

### 安装步骤

1. **安装 Wails CLI**
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```

2. **克隆仓库**
   ```bash
   git clone https://github.com/yourusername/scoop-x.git
   cd scoop-x
   ```

3. **安装依赖**
   ```bash
   # 安装 Go 依赖
   go mod download

   # 安装前端依赖
   cd frontend
   pnpm install
   cd ..
   ```

### 开发模式

运行实时开发模式（支持热重载）：

```bash
wails dev
```

该命令会：
- 启动 Vite 开发服务器用于前端
- 启动 Go 后端
- 启用前端变更的热重载
- 在 http://localhost:34115 提供开发服务器，方便浏览器调试

### 构建打包

构建生产环境可执行文件：

```bash
wails build
```

输出的二进制文件位于 `build/bin/` 目录下。

## 🎯 开发计划

- [x] 仪表盘总览
- [x] 软件搜索与浏览
- [x] 已安装软件管理
- [x] Bucket 管理
- [x] 操作历史记录
- [ ] 深色模式 / 主题切换
- [ ] 软件更新通知
- [ ] 批量操作优化
- [ ] 导入/导出软件包列表

## 🤝 参与贡献

欢迎提交 Pull Request 参与贡献！

1. Fork 本仓库
2. 创建功能分支（`git checkout -b feature/amazing-feature`）
3. 提交更改（`git commit -m '添加某个功能'`）
4. 推送到远程分支（`git push origin feature/amazing-feature`）
5. 发起 Pull Request

## 📄 开源协议

本项目基于 MIT 协议开源，详见 [LICENSE](LICENSE) 文件。

## 🙏 致谢

- [Scoop](https://scoop.sh/) - 优秀的 Windows 包管理器
- [Wails](https://wails.io/) - 基于 Go 的桌面应用开发框架
- [Vue.js](https://vuejs.org/) - 渐进式 JavaScript 框架
- [Tailwind CSS](https://tailwindcss.com/) - 实用优先的 CSS 框架

---

<div align="center">
为 Windows 开发者社区用心打造 ❤️
</div>
