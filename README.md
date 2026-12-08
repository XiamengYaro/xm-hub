<div align="center">

# XM-Hub

[![Stars](https://img.shields.io/github/stars/XiamengYaro/xm-hub?style=for-the-badge&logo=data:image/svg%2bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZlcnNpb249IjEiIHdpZHRoPSIxNiIgaGVpZ2h0PSIxNiI+PHBhdGggZD0iTTggLjI1YS43NS43NSAwIDAgMSAuNjczLjQxOGwxLjg4MiAzLjgxNSA0LjIxLjYxMmEuNzUuNzUgMCAwIDEgLjQxNiAxLjI3OWwtMy4wNDYgMi45Ny43MTkgNC4xOTJhLjc1MS43NTEgMCAwIDEtMS4wODguNzkxTDggMTIuMzQ3bC0zLjc2NiAxLjk4YS43NS43NSAwIDAgMS0xLjA4OC0uNzlsLjcyLTQuMTk0TC44MTggNi4zNzRhLjc1Ljc1IDAgMCAxIC40MTYtMS4yOGw0LjIxLS42MTFMNy4zMjcuNjY4QS43NS43NSAwIDAgMSA4IC4yNVoiIGZpbGw9IiNlYWM1NGYiLz48L3N2Zz4=&logoSize=auto&label=stars&labelColor=444444&color=eac54f)](https://github.com/XiamengYaro/xm-hub/)
![Version](https://img.shields.io/badge/version-v1.0.0-0ea5e9?style=for-the-badge&labelColor=444444)
![Go](https://img.shields.io/badge/Go-CGO__ENABLED%3D0-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=444444)

[![Issues](https://img.shields.io/github/issues/XiamengYaro/xm-hub?style=for-the-badge&label=issues&labelColor=444444&color=1F883D&logo=github)](https://github.com/XiamengYaro/xm-hub/issues)
[![Pull requests](https://img.shields.io/github/issues-pr/XiamengYaro/xm-hub?style=for-the-badge&label=pull%20requests&labelColor=444444&color=1F883D&logo=github)](https://github.com/XiamengYaro/xm-hub/pulls)
![Stack](https://img.shields.io/badge/stack-Go%20%2B%20React%2019%20%2B%20SQLite-4F46E5?style=for-the-badge&labelColor=444444) <br />

[架构设计文档](docs/ARCHITECTURE.md) |
[核心能力](#核心能力与技术特性) |
[支持平台](#支持平台与设备) |
[部署与构建](#部署构建与环境变量)

[提交问题](https://github.com/XiamengYaro/xm-hub/issues/new) |
[Star History](#统计数据)

</div>

`XM-Hub` 是面向个人 NAS、家庭服务器与云边协同场景的现代化自托管服务整理与多主机监控平台。项目以单个静态编译的 Go 二进制（`xmhub`，内嵌 React 19 SPA 与纯 Go SQLite WAL）同时提供 **Server 主控端** 与 **跨平台 Agent 采集端**，集成 Bento 服务导航、5 套视觉皮肤与四层动态背景、跨平台实时硬件监控、Docker 容器控制以及 FRP 内网穿透统一管理面板。

> **使用说明与安全建议**：本项目面向个人及家庭/小型团队自部署场景。若需通过云服务器或反向代理暴露至公网，请务必保持默认的 `XM_AUTH_MODE=local`（内置 Argon2id 登录鉴权 + HttpOnly 会话 Cookie + 登录限流）并搭配 HTTPS 反向代理使用；切勿在公网环境中设置 `XM_AUTH_MODE=none` 或直接暴露未鉴权的 `frpc` / `frps` 管理端口。

## 核心能力与技术特性

- **单二进制 Server + 跨平台 Agent 协同架构**
  - **零依赖全内嵌交付**：基于 `CGO_ENABLED=0` 将 Go 后端与 Vite 构建的 React 19 + TypeScript + Tailwind CSS v4 前端（`//go:embed`）打包为单个 ~15 MB 可执行文件，使用纯 Go `modernc.org/sqlite`（WAL 模式 + 单写连接串行化），无外部运行时依赖。
  - **反向 WebSocket 穿透上报**：远程节点 Agent 主动发起出站 `ws://` / `wss://` 长连接接入主控端，支持断线指数退避重连与 `context.AfterFunc` 优雅退出；内网 NAS、公网云主机、macOS 与 Windows 无需暴露额外入站端口即可实时汇总状态。
- **Bento 服务导航、双链切换与全局命令面板**
  - **自由工作区与拖拽排序**：支持多工作区与多分组整理，`1x1` / `2x1` / `2x2` 三种 Bento 卡片尺寸及 `@dnd-kit` 跨分组拖拽；支持内网（LAN）/ 外网（WAN）双地址按访问域名自动切换或手动锁定，内置并发 HTTP(S) / TCP 端口探活。
  - **全局命令面板（`Cmd+K` / `Ctrl+K`）**：基于浏览器原生 `Intl.Collator` 支持中文拼音首字母与关键字模糊检索，集成服务跳转、Docker 容器快捷启停/重启、皮肤/主题切换及外部搜索引擎直达。
- **5 套视觉皮肤与四层动态背景引擎**
  - **一键切换设计系统**：内置 `极简现代 (minimal-bento)`、`苹果留白 (pure-clean)`、`瑞士紧凑 (swiss-compact)`、`液态毛玻璃 (liquid-glass)` 与 `赛博流光 (cyber-ambient)` 五套主题皮肤，支持深色 / 浅色 / 跟随昼夜自动切换。
  - **四层合成动态舞台**：支持静态壁纸/定时轮播、MP4/WebM 循环视频（上传时自动截取首帧 WebP 海报、后台标签页自动暂停）、原生 WebGL2 4 套着色器预设（Mesh / Aurora / Starfield / Waves，支持自定义 GLSL 实时编译校验与低帧率自动降级）、昼夜光线与 Open-Meteo 天气粒子氛围，并保留 `?safe=1` 安全恢复模式入口。
- **多主机实时监控与 Docker 容器管理**
  - **跨平台磁盘与硬件采集**：覆盖 Linux（含 fnOS `trimafs` / `fuse.rclone` / `efivarfs` 过滤）、macOS（Apple Silicon M 系列与 APFS 容器卷去重）及 Windows（支持可选 LibreHardwareMonitor 温度读取）。
  - **零依赖 Docker REST 控制**：直接通过 Unix Socket（含 macOS OrbStack / Docker Desktop / Colima 自动探测）或 Windows Named Pipe 连接 Docker Daemon 并订阅 `/events` 事件流，支持自动发现一键纳管卡片、`xm.*` 容器标签覆盖，以及核心容器防误停保护。
- **FRP 内网穿透接管与安全代理**
  - **零公网暴露代理 `frps`**：支持通过已接入的云主机 Agent 反向 WebSocket 回环代理访问远端 `frps` Dashboard（内置严格回环地址与重定向 SSRF 防护），无需在公网暴露 `:7500` 管理端口即可实时查看总览与 7 日流量趋势图。
  - **热管理 `frpc` 与防失联保护**：对接 `frpc` Store API（`:7400`）动态增删改 `HTTP` / `HTTPS` / `TCP` / `UDP` 隧道；强制锁定 `xmhub-*` 核心管理隧道与面板自身端口禁止删除；每次变更前自动备份 `frpc_store.json` 快照至持久化目录，支持一键补回，且可与服务卡片/Docker 容器联动「一键穿透」并回填外网地址。
- **全能图标工坊与无损持久化迁移**
  - **四种图标来源**：本地上传（SVG 自动去脚本与事件属性 XSS 清洗）、后端抓取目标站点 Favicon、内置自托管应用图标库一键本地化缓存，以及纯文字/Emoji 徽章（支持深色模式滤镜微调）。
  - **单 `/data` 卷持久化与脱敏备份**：所有数据集中于 `/data`（SQLite 数据库、上传资源、FRP 加密密钥 `.frp_key` 与隧道快照），支持 JSON 配置导入/导出与在线 `VACUUM INTO` 全量 ZIP 备份（含 SHA-256 校验、Zip Slip 防护及自动抹除 Session 与 FRP 密码）。

## 支持平台与设备

### 服务端（主控端 `xmhub server`）

| 系统与环境 | 架构 | 支持情况 | 运行要求 |
|---|---|---|---|
| Linux / NAS（Debian / Ubuntu / fnOS 等） | `amd64` / `arm64` / `armv7` | ✓ 完整支持 | Docker Compose 或原生 `systemd`；可选挂载 `/var/run/docker.sock` 管理本机容器 |
| macOS | `arm64` / `amd64` | ✓ 完整支持 | 原生二进制运行，可用于本地开发与局域网主控 |
| Windows | `amd64` / `arm64` | △ 理论可用，酌情支持 | 原生二进制运行，完整兼容服务端特性 |

### 远程节点（采集端 `xmhub agent`）

| 平台与方式 | 架构 / 接入方式 | 支持情况 | 说明 |
|---|---|---|---|
| Linux / PVE / 云服务器 | 原生 `systemd` / Docker 容器 | ✓ 完整支持 | 完整采集硬件监控、温度、Docker 容器，并可作为远端内网 HTTP 代理节点 |
| macOS（Apple Silicon / Intel） | 原生 `LaunchAgent` / `xmhub agent install` | ✓ 完整支持 | 已实机验证 Apple Silicon；自动去重 APFS 卷并探测 OrbStack / Docker Desktop |
| Windows 10 / 11 | 原生 Windows Service（`install-agent-windows.ps1`） | △ 理论可用，酌情支持 | 支持固定盘符去重、Named Pipe Docker 与可选 LibreHardwareMonitor 温度 |
| OpenWrt 软路由 | 原生二进制 + `procd`（`openwrt-init.sh`） | △ 理论可用，酌情支持 | 极低内存占用，支持 `linux/amd64`、`linux/arm64` 与 `linux/armv7` |

**✓ 完整支持**：主流程与核心功能均经过实机部署与自动化测试验证。

**△ 理论可用，酌情支持**：架构上完全兼容并已通过交叉编译，部分平台受限于宿主机环境或驱动权限，需按需实测调整。

**注**：
- 通过 Nginx / OpenResty / Caddy / WAF 将公网 HTTPS 流量反代至主控端（如 `:8686` 或 `:8080`）时，请调大请求体限制（建议 `client_max_body_size 260m;` 以支持视频背景与全量 ZIP 备份上传）并正确转发 `Upgrade`、`Connection` 头与长连接超时（建议 `proxy_read_timeout 3600s;`），以保障实时遥测和远程 Agent 的 `/api/ws`、`/api/agent/ws` 稳定通信。

## 部署、构建与环境变量

### Docker Compose 一键部署

```bash
git clone https://github.com/XiamengYaro/xm-hub.git
cd xm-hub
# 按需修改 deploy/docker-compose.yml 中的端口、XM_LOCAL_HOST_IP 与时区
docker compose -f deploy/docker-compose.yml up -d
```

如需构建多架构容器镜像（`linux/amd64`、`linux/arm64`、`linux/arm/v7`）：

```bash
make docker-buildx
```

### 原生单二进制部署与多端 Agent 接入

编译全部 7 个平台二进制或本机单二进制后，直接分发运行即可：

```bash
# Server 端直接启动（推荐公网场景保持 XM_AUTH_MODE=local）
XM_PORT=8686 XM_DATA_DIR=/opt/xm-hub/data XM_AUTH_MODE=local ./bin/xmhub server
```

在主控端右上角 **「主机节点」→「新增主机」** 获取一次性 `HostToken` 后，按目标设备选择接入方式：

- **Docker 宿主机**：使用 [deploy/docker-compose.agent.yml](deploy/docker-compose.agent.yml)
- **Linux / PVE**：`sudo sh deploy/scripts/install-agent.sh --server https://hub.example.com --token <HostToken>`
- **OpenWrt 软路由**：参考 [deploy/scripts/openwrt-init.sh](deploy/scripts/openwrt-init.sh) 注册 `procd` 服务
- **macOS**：`./xmhub agent install --server https://hub.example.com --token <HostToken> && ./xmhub agent start`
- **Windows**：以管理员身份运行 [deploy/scripts/install-agent-windows.ps1](deploy/scripts/install-agent-windows.ps1)

### 本地开发构建与测试

```bash
# 1. 启动后端开发服务（默认 :8080，数据位于 ./data）
make dev-server

# 2. 启动前端 Vite 热更新开发服务（React 19 + TypeScript + Tailwind v4）
pnpm --dir web install
make dev-web

# 3. 前端类型检查与生产构建，并内嵌编译单二进制 ./bin/xmhub
make build

# 4. 运行全量 Go 竞态单元测试
go test -race -count=1 ./...

# 5. 交叉编译全部 7 个平台二进制（Linux / macOS / Windows）
make build-all
```

### 环境变量与卷挂载

#### Server 端与 FRP 模块环境变量

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `XM_PORT` | `8080` | 统一 HTTP / WebSocket 监听端口 |
| `XM_DATA_DIR` | `./data` | 持久化数据目录（`xmhub.db`、`assets/`、`.frp_key`、`frp-snapshots/`） |
| `XM_AUTH_MODE` | `local` | 鉴权模式：`local`（内置账号登录）或 `none`（仅限可信内网/前置鉴权后） |
| `XM_LOCAL_HOST_ENABLED` | `true` | 是否采集主控端本机硬件与 Docker 状态 |
| `XM_LOCAL_HOST_NAME` / `XM_LOCAL_HOST_IP` | 主机名 / 自动探测 | 本机节点展示名称与默认内网 IP |
| `XM_DOCKER_READONLY` | `false` | 设为 `true` 时禁止通过面板启停/重启本机 Docker 容器 |
| `XM_PROBE_INTERVAL_SEC` | `30` | 服务卡片 HTTP / TCP 探活周期（秒，最小 `5`） |
| `XM_FRPC_URL` / `XM_FRPC_USER` / `XM_FRPC_PASS` | 空 | 可选初始 `frpc` Store API 地址与 Basic Auth 凭据 |
| `XM_FRPC_HOST_ID` | `local` | 执行 `frpc` 请求的节点（`local` 或在线 Agent ID） |
| `XM_FRPS_URL` / `XM_FRPS_USER` / `XM_FRPS_PASS` | 空 | 可选初始 `frps` Dashboard 地址与 Basic Auth 凭据 |
| `XM_FRPS_HOST_ID` | `local` | 执行 `frps` 请求的节点（如填写公网 Agent ID 则走反向 WS 代理） |
| `XM_FRP_DOMAIN_SUFFIX` / `XM_FRP_PUBLIC_HOST` | 空 | FRP 面板默认域名后缀与公网出口 IP/域名 |

#### Agent 端环境变量与容器挂载

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `XM_SERVER_URL` | 必填 | 主控端地址（支持 `http://`、`https://`、`ws://`、`wss://`） |
| `XM_AGENT_TOKEN` | 必填 | 主控端颁发的一次性节点认证 Token |
| `XM_INTERVAL_SEC` | `2` | 硬件指标上报间隔（秒） |
| `XM_DOCKER_HOST` / `DOCKER_HOST` | 自动探测 | 自定义 Docker Socket / Named Pipe 端点 |
| `XM_DOCKER_READONLY` | `false` | 设为 `true` 时禁止远程启停/重启该节点容器 |
| `XM_LHM_URL` | 空 | 可选 Windows LibreHardwareMonitor JSON 温度接口地址 |

| 容器路径 | 宿主机默认路径 | 用途 |
|---|---|---|
| `/data` | `./data` | SQLite 数据库（`xmhub.db`）、图标/壁纸/视频资源、FRP 密钥与配置快照 |
| `/var/run/docker.sock` | `/var/run/docker.sock` | 宿主机 Docker 容器状态采集、事件订阅与启停控制 |
| `/proc` / `/sys` | `/proc` / `/sys`（只读） | 容器化部署时读取宿主机真实硬件监控与温度信息 |

## AI 辅助开发声明

本项目为纯 AI Vibe Coding 生成——全部后端 Go 引擎、前端 React 19 控制台、Docker / 系统服务脚本、单元测试与架构文档均由 **Antigravity (Google DeepMind)** 编写，并通过本地自动化测试及 Linux NAS（fnOS）、阿里云轻量服务器与 macOS（Apple Silicon）多端实机部署验证。

## 开源组件与致谢

本项目（© 2026 Xiameng）的构建与运行依赖于以下优秀开源组件：

- [go-chi/chi](https://github.com/go-chi/chi) — 轻量、可组合的 Go HTTP 路由
- [gorilla/websocket](https://github.com/gorilla/websocket) — 实时监控与 Agent 反向长连接通道
- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) — 纯 Go 无 CGO SQLite 驱动
- [shirou/gopsutil](https://github.com/shirou/gopsutil) — 跨平台系统与硬件指标采集
- [kardianos/service](https://github.com/kardianos/service) — 跨平台原生系统服务守护封装
- [React](https://react.dev/) / [Tailwind CSS](https://tailwindcss.com/) / [dnd-kit](https://dndkit.com/) / [Zustand](https://zustand-demo.pmnd.rs/) / [Lucide Icons](https://lucide.dev/)

## 统计数据

[![Star History Chart](https://api.star-history.com/svg?repos=XiamengYaro/xm-hub&type=Date)](https://www.star-history.com/#XiamengYaro/xm-hub&Date)

## 贡献者

[![](https://contrib.rocks/image?repo=XiamengYaro/xm-hub)](https://github.com/XiamengYaro/xm-hub/graphs/contributors)
