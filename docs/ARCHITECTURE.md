# XM-Hub — 现代 NAS 服务管理与多主机监控平台架构与实现方案 (v1.1 定稿)

> [!NOTE]
> 本文档为 **XM-Hub** 项目的定稿架构与实现蓝图，涵盖核心定位、跨平台多主机拓扑（Linux / NAS / OpenWrt / macOS / Windows）、四层动态背景引擎、全能图标管线、Bento 自由布局、单人极简鉴权、SQLite 单卷持久化、API/WS 协议规范与三阶段开发规划。

---

## 1. 目标与需求边界总览

构建一款面向单人自用 Homelab / 多设备（NAS + 软路由 + PVE + Mac + Windows）环境的现代化服务管理与轻量监控平台，兼顾**桌面级视觉个性化美学**与**跨主机高效服务整理及容器控制**。

| 维度 | 定稿方案 |
| :--- | :--- |
| **项目标识** | 名称：`XM-Hub` \| CLI：`xmhub` \| 环境变量前缀：`XM_*` \| Docker Labels 前缀：`xm.*` |
| **核心定位** | 服务导航整理 + 在线探活 + 多主机硬件监控（CPU/内存/磁盘/网络/温度）+ 远程 Docker 状态查看与基础启停/重启；首版聚焦基础设施微件，架构保留第三方应用微件扩展位 |
| **多主机拓扑** | 首版即支持多主机（主 NAS + 软路由 / PVE / macOS / Windows / 迷你主机）；主控端内置本机采集，远程主机运行轻量同源跨平台 Agent；无 Agent 设备降级为纯网络探活节点 |
| **视觉与动态背景** | 桌面级深度个性化：三合一背景引擎（静态图/轮播 + 循环视频 + WebGL2 着色器特效）+ 昼夜/天气氛围联动 + 多套皮肤（液态毛玻璃 / 极简 Bento / 赛博流光）+ 自定义 CSS & GLSL Shader 注入（含 `?safe=1` 安全逃生门） |
| **图标与服务整理** | 全能图标系统（上传/自动抓 Favicon/图标库本地化缓存/深浅色适配）、内外网双地址智能切换、Docker 自动发现与一键纳管、Bento 自由拖拽与多工作区、`Cmd+K` 全局搜索 |
| **安全与鉴权** | 纯单人自用极简鉴权（唯一管理员门禁，可通过 `XM_AUTH_MODE=none` 关闭内置登录交由局域网/Tailscale/反代保护）；Agent 采用独立 Token 鉴权并支持只读模式 |
| **技术栈与持久化** | **Go（主控端 + 同源跨平台 Agent 单二进制）+ React 19 / TypeScript / Vite / Tailwind CSS v4**；纯 Go SQLite + 单 `/data` 挂载目录持久化 + 一键 JSON/ZIP 全量备份迁移 |

---

## 2. 总体系统架构设计

### 2.1 单二进制双模式与跨平台多主机拓扑

整个后端与节点采集器共享同一份 Go 代码库，编译为单一静态二进制 `xmhub`（通过子命令 `xmhub server` 与 `xmhub agent` 切换角色），静态前端产物通过 Go `embed.FS` 直接内嵌进服务端二进制中。

```mermaid
flowchart TB
    subgraph Client["浏览器客户端 (React 19 SPA)"]
        UI["Bento 自由网格 / 多工作区 / Cmd+K"]
        BGEngine["四层动态背景引擎 (静态/视频/WebGL2/昼夜天气)"]
        ThemeMgr["多皮肤 Token + 自定义 CSS/Shader 沙箱"]
    end

    subgraph MainNAS["主控 NAS — 单容器 (xmhub server)"]
        HTTP["HTTP REST API + 静态前端 (embed.FS)"]
        WSHub["WebSocket Hub (前端推送 + Agent 网关)"]
        Probe["并发探活调度器 (HTTP/TCP)"]
        IconSvc["全能图标管线 (上传/Favicon代理/图标库本地化)"]
        WeatherSvc["气象缓存代理 (Open-Meteo)"]
        LocalAgent["内置 Local Collector (直连本机硬件与 Docker)"]
        DB[("SQLite WAL (/data/xmhub.db)")]
        Assets[("媒体资产卷 (/data/assets)")]
    end

    subgraph RemoteLinux["远程 Linux / PVE / 辅 NAS"]
        AgentL["xmhub agent (Docker 或 systemd)"]
        DockerL["Unix Socket (/var/run/docker.sock)"]
        SysL["宿主机指标 (/proc /sys)"]
        AgentL --> DockerL
        AgentL --> SysL
    end

    subgraph RemoteMac["远程 macOS (Mac mini / MacBook)"]
        AgentM["xmhub agent (launchd 服务)"]
        DockerM["自动探测 OrbStack / Docker Desktop / Colima"]
        SysM["gopsutil + APFS 卷组去重"]
        AgentM --> DockerM
        AgentM --> SysM
    end

    subgraph RemoteWin["远程 Windows (PC / Server)"]
        AgentW["xmhub agent (原生 Windows Service)"]
        DockerW["Named Pipe (npipe:////./pipe/docker_engine)"]
        SysW["gopsutil + Fixed 本地盘符 + 可选 LHM 温度"]
        AgentW --> DockerW
        AgentW --> SysW
    end

    subgraph RemoteRouter["OpenWrt 软路由 / 无 Docker 主机"]
        AgentR["xmhub agent (静态单二进制, 自动跳过 Docker)"]
        SysR["系统硬件指标"]
        AgentR --> SysR
    end

    subgraph Agentless["无 Agent 设备 (光猫 / 交换机 / 嵌入式设备)"]
        DevC["HTTP / TCP 端口服务"]
    end

    Client <-->|"HTTPS / WSS (REST + 实时推送)"| HTTP
    Client <-->|"WSS 实时指标/容器流"| WSHub
    HTTP --> DB
    HTTP --> Assets
    HTTP --> IconSvc
    HTTP --> WeatherSvc
    LocalAgent --> WSHub
    AgentL <-->|"反向 WSS 长连接 (Bearer Token)"| WSHub
    AgentM <-->|"反向 WSS 长连接 (Bearer Token)"| WSHub
    AgentW <-->|"反向 WSS 长连接 (Bearer Token)"| WSHub
    AgentR <-->|"反向 WSS 长连接 (Bearer Token)"| WSHub
    Probe -->|"定时探活"| DevC
    Probe -->|"定时探活"| RemoteLinux
```

### 2.2 核心架构决策：Agent 主动反向 WebSocket

1. **零入站端口暴露**：OpenWrt、NAT 后主机、Windows/Mac 设备无需开放入站端口，只要单向可达主控端即可上线。
2. **双向实时低延迟**：同一条 WSS 长连接承载 2 秒粒度硬件指标推送、Docker `/events` 增量快照，以及即时下发 `start / stop / restart` 控制指令与结果回传。
3. **跨平台低资源占用与平滑降级**：Agent 常驻内存仅约 10–18MB；未运行或未安装 Docker 的设备自动设置 `docker_enabled=false` 纯上报硬件，零报错。

### 2.3 跨平台 Agent 采集适配矩阵 (`*_linux.go`, `*_darwin.go`, `*_windows.go`)

| 模块 | Linux / NAS / OpenWrt | macOS (Apple Silicon & Intel) | Windows (PC / Server) |
| :--- | :--- | :--- | :--- |
| **Docker 引擎连接** | 默认 `unix:///var/run/docker.sock`（支持 `XM_DOCKER_HOST` / `DOCKER_HOST`） | 按序自动探测 `~/.orbstack/run/docker.sock` → `~/.docker/run/docker.sock` → `~/.colima/default/docker.sock` → `/var/run/docker.sock` | 默认连接 Named Pipe `npipe:////./pipe/docker_engine`（兼容 Docker Desktop / Rancher Desktop） |
| **磁盘去重与过滤** | 过滤 `tmpfs`/`overlay`/`squashfs` 等虚拟文件系统，按块设备去重并支持 `/host/rootfs` 前缀修正 | **APFS 卷组去重**：避免 `/` 与 `/System/Volumes/Data` 双重计数，仅保留主系统卷 `Macintosh HD` 与 `/Volumes/*` 外接卷 | 仅枚举 `Fixed` 本地磁盘（`C:\`、`D:\` 等），忽略光驱和未就绪移动存储 |
| **温度采集** | 读取 `/sys/class/thermal` 与 `hwmon` (`*float64`) | 零 CGO 默认为 `nil`（平滑隐藏，避免阻断交叉编译） | 默认为 `nil`；支持可选 `XM_LHM_URL` 读取本机 LibreHardwareMonitor JSON |
| **开机自启** | 内置 `kardianos/service` 管理 `systemd` / OpenWrt `procd` | 内置 `kardianos/service` 管理 `launchd` | 内置 `kardianos/service` 管理原生 Windows Service |

---

## 3. 核心子系统深度设计

### 3.1 桌面级视觉与四层动态背景引擎

```mermaid
flowchart LR
    L1["Layer 1: 基础画布层\n纯色 / 静态壁纸 / 轮播 / 视频壁纸"]
    L2["Layer 2: GPU WebGL2 Shader 层\n流体渐变 / 极光 / 星空 / 波纹 / 自定义 GLSL"]
    L3["Layer 3: 昼夜与天气氛围层\n太阳高度色调插值 + 雨/雪/云 Canvas2D 粒子"]
    L4["Layer 4: 融合与可读性遮罩\nScrim 压暗 + 细腻噪点纹理"]
    UI["Layer 5: 主交互层\nLiquid Glass / Minimal Bento / Cyber 卡片"]

    L1 --> L2 --> L3 --> L4 --> UI
```

- **三套皮肤 Token (`data-skin`)**：`liquid-glass`（液态毛玻璃）、`minimal-bento`（极简高对比便当盒）、`cyber-ambient`（赛博暗夜流光），均支持 `dark` / `light` 模式及毛玻璃模糊度（`0–40px`）、卡片不透明度（`0.15–0.95`）、背景压暗遮罩实时微调。
- **视频与 WebGL2 省电策略**：视频自动提取首帧 `.poster.webp`；WebGL2 限制 `DPR <= 1.5`；所有动画绑定 `visibilitychange`（切后台自动暂停）与 `prefers-reduced-motion`；Shader 保存前离屏试编译校验，运行时带 FPS 看门狗降级。
- **昼夜/天气氛围联动**：按时间/经纬度计算 `daylight` 曲线；后端代理缓存 Open-Meteo 气象数据（断网静默回退）。
- **自定义 CSS/GLSL 安全逃生门**：访问 `?safe=1` 自动跳过全部自定义样式与自定义着色器并展示恢复横幅。

### 3.2 全能图标系统（Omni-Icon Pipeline）

统一落盘 `/data/assets/icons/` 并同源强缓存分发，彻底消除局域网 Mixed Content 拦截、CORS 失败与暗黑模式不可见问题：
1. **本地上传**（SVG/PNG/WebP/ICO，SVG 经 Go 白名单 Sanitizer 剔除脚本防范 XSS）。
2. **后端代理抓取 Favicon**（5s 超时 + 协议白名单，自动选最高分辨率图标并本地化）。
3. **内置/在线图标库检索与本地化缓存**（`lucide-react` + `selfh.st/icons` / `dashboard-icons` 本地缓存）。
4. **文字/Emoji 徽章**及统一图标精修（底色、圆角、内边距、`darkModeFilter`）。

### 3.3 Bento 自由网格、内外网切换、`Cmd+K` 与极简鉴权

- **Bento 网格**：`@dnd-kit/core` + `@dnd-kit/sortable` + CSS Grid（`1x1` / `2x1` / `2x2`），支持多工作区、分组折叠与跨分组拖拽持久化。
- **内外网双地址解析**：支持 `auto` / `internal` / `external` 模式；`auto` 命中 `localhost`、RFC1918 私网段、Tailscale `100.64/10`、`.local/.lan/.home.arpa` 及自定义内网后缀时优先 `internal_url`，否则 `external_url`，单侧留空自动回退。
- **Docker 发现与保护**：支持可选 `xm.enable`、`xm.name`、`xm.group`、`xm.icon`、`xm.url.internal`、`xm.url.external`、`xm.protected=true` 标签；Agent 自动识别自身容器并强制开启防误停保护；支持 `XM_DOCKER_READONLY=true`。
- **`Cmd+K` 全局命令面板**：模糊搜服务（含拼音首字母）、检索容器快捷启停、切换外观/网络模式、外部搜索兜底。
- **极简单人鉴权 (`XM_AUTH_MODE`)**：`local`（Argon2id + HttpOnly Session Cookie + IP 限流）或 `none`（免登，交给局域网/Tailscale/反代保护）。

---

## 4. 数据库 Schema 与持久化 (`/data`)

采用 `modernc.org/sqlite`（WAL 模式 + 单连接写串行防锁 + 内嵌 SQL Migrations）。

```text
/data/
├── xmhub.db                 # SQLite 主数据库 (+ -wal / -shm)
└── assets/
    ├── icons/               # 本地化图标
    ├── wallpapers/          # 静态壁纸 + .thumb.webp
    └── videos/              # 动态视频壁纸 + .poster.webp
```

核心数据表：`admin_users`、`sessions`、`hosts`、`workspaces`、`groups`、`services`、`assets`、`settings`、`host_metric_samples`（每分钟采样、保留 24 小时）。支持纯配置 `JSON` 导入导出以及基于 `VACUUM INTO` + `/data/assets/` 的全量一致性 `ZIP` 热备迁移包。

---

## 5. REST API 与 WebSocket 协议

- **REST API**：
  - 系统与鉴权：`GET /api/system/bootstrap`、`POST /api/auth/setup|login|logout`
  - 多主机：`GET/POST /api/hosts`、`PATCH/DELETE /api/hosts/:id`、`POST /api/hosts/:id/rotate-token`、`GET /api/hosts/:id/metrics?range=1h|24h`
  - Docker：`GET /api/hosts/:id/containers`、`POST /api/hosts/:id/containers/:cid/:action`
  - 看板编排：`GET /api/dashboard`、`/api/workspaces`、`/api/groups`、`/api/services`、`PUT /api/services/reorder`
  - 图标与资产：`POST /api/assets/upload`、`POST /api/icons/fetch-favicon`、`GET /api/icons/library`、`GET /api/assets/:kind/:filename`
  - 外观与备份：`GET/PUT /api/settings/appearance`、`GET /api/weather`、`GET/POST /api/backup/json|zip`
- **WebSocket**：
  - `GET /api/ws`：向前端推送 `host.status`、`host.metrics`、`host.containers`、`service.probe`。
  - `GET /api/agent/ws`：Agent 携带 `Authorization: Bearer <host_token>` 接入，收发 `agent.hello`、`metric.report`、`docker.snapshot`、`command.exec`、`command.result`、`ping/pong`。

---

## 6. 分阶段开发路线图

- **Phase 1（当前实施）**：Go Monorepo + SQLite WAL + 单管理员极简鉴权 + 跨平台 Server/Agent 反向 WS 协议（Linux/macOS/Windows 采集与 `kardianos/service`）+ Docker Client 发现与启停 + 并发探活 + React 19 Liquid Glass 基础导航、Bento 拖拽、多工作区、内外网双地址切换与主机/容器抽屉。
- **Phase 2**：四层动态背景引擎（视频首帧+后台暂停 / WebGL2 四套 Shader / 昼夜与 Open-Meteo 天气氛围层）、Minimal Bento & Cyber 皮肤、实时调参、CSS/GLSL 编辑器 + `?safe=1` 逃生门、全能图标管线（上传/Favicon/图标库本地化）。
- **Phase 3**：`Cmd+K` 全局命令与聚合搜索、JSON/ZIP 无损备份迁移、多架构 `Dockerfile`、`docker-compose` 与 Linux/OpenWrt/macOS/Windows 部署脚本。
