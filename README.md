# XM-Hub

现代化本地 NAS 服务管理与跨平台多主机监控平台（单二进制 `xmhub` 同时支持主控端与远程节点 Agent）。

## 核心特性
- **多主机统一监控与 Docker 控制**：主控端内置本机采集，远程主机支持 Linux / PVE / OpenWrt / macOS / Windows 轻量反向 WebSocket Agent，支持 Docker 自动发现、容器启停/重启、`xm.*` Labels 及防误停保护。
- **5 套视觉皮肤与四层动态背景**：`极简现代`、`苹果留白`、`瑞士紧凑`、`液态毛玻璃`、`赛博流光`；支持静态壁纸/轮播、循环视频（自动首帧海报）、原生 WebGL2 4 套着色器、昼夜与 Open-Meteo 天气氛围、自定义 CSS/GLSL 及 `?safe=1` 安全逃生门。
- **全能图标与 Bento 整理**：本地上传（SVG 自动去脚本 XSS 清洗）、后端抓 Favicon、内置应用图标库本地化缓存、文字/Emoji 徽章；`@dnd-kit` 跨分组拖拽、内外网双地址自动切换、`Cmd+K` 全局命令面板（含拼音首字母与聚合搜索）。
- **单 `/data` 卷持久化与无损迁移**：SQLite WAL + `/data/assets/`，支持纯 JSON 配置快照与在线一致性 ZIP 全量备份包（含 SHA-256 校验）。

## 目录与文档
- 完整架构设计文档：[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)

## Docker Compose 一键部署

```bash
# 主控 NAS 部署（先检查 deploy/docker-compose.yml 中的内网 IP 与时区）
docker compose -f deploy/docker-compose.yml up -d

# 构建多架构容器镜像 (linux/amd64, linux/arm64, linux/arm/v7)
make docker-buildx
```

## 本地开发与单二进制构建

```bash
# 1. 启动后端开发服务 (默认 :8080, 数据存放在 ./data)
make dev-server

# 2. 启动前端 Vite 热更新开发服务
pnpm --dir web install
make dev-web

# 3. 编译前端并内嵌为单一二进制 ./bin/xmhub
make build

# 4. 交叉编译全部 7 个平台二进制 (Linux/macOS/Windows)
make build-all
```

## 远程节点 Agent 部署

在主控端右上角 **「主机在线」** 抽屉中新增节点，获取一次性 `HostToken` 后：

- **Docker 宿主机**：使用 [deploy/docker-compose.agent.yml](deploy/docker-compose.agent.yml)
- **Linux / PVE**：`sudo sh deploy/scripts/install-agent.sh --server ws://192.168.1.10:8080 --token <HostToken>`
- **OpenWrt 软路由**：参考 [deploy/scripts/openwrt-init.sh](deploy/scripts/openwrt-init.sh) 注册 `procd` 服务
- **macOS**：`./xmhub agent install --server ws://192.168.1.10:8080 --token <HostToken> && ./xmhub agent start`
- **Windows**：运行 [deploy/scripts/install-agent-windows.ps1](deploy/scripts/install-agent-windows.ps1) 注册原生 Windows Service
