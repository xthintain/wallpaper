# wallpaper

> 本机与局域网使用的壁纸控制服务（可运行骨架）：规划通过 HTTP + SSE 管理壁纸包与播放会话，不把壁纸画到桌面上。

**English overview** — A small, self-hosted wallpaper control service written in Go. Its design is to store wallpaper packages and playback sessions, report displays, and push state over SSE; it never decodes media or renders wallpaper on a desktop, leaving that to a local or LAN-side player agent. The repository is currently a working skeleton — health, readiness, the SSE endpoint (which so far sends a single `ready` frame) and the middleware chain are functional, while the wallpaper / display / playback business routes answer `501 not_implemented` until the feature lands.

![CI](https://github.com/xthintain/wallpaper/actions/workflows/ci.yml/badge.svg)
![Go 1.25+](https://img.shields.io/badge/go-1.25%2B-00ADD8)
![License: PolyForm Noncommercial 1.0.0](https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-orange)

## 简介

服务定位是**控制面 + 资产收发**：登记壁纸包（video / web / scene / application，只存不解）、保存代理上报的显示器、维护按屏绑定的播放会话（play / pause / stop / mute 与动态属性），并通过 SSE 推送状态变化。配置、认证与部署的完整决策见 [`docs/project-principles.md`](docs/project-principles.md)。

当前是可运行的骨架：健康检查、就绪探测、SSE（目前只发送一条 `ready` 帧）与中间件链路已实现；壁纸包登记、显示器上报与播放会话这些业务路由统一返回 `501 not_implemented`，随功能落地逐步替换。本文档凡描述这些业务行为的部分，均指目标设计。

技术选型：Go 1.25+、标准库 `net/http`（`ServeMux` 方法 + 路径参数）、`log/slog` JSON 日志、纯 Go SQLite（`modernc.org/sqlite`）、TOML 配置（`pelletier/go-toml/v2`）。无 CGO，单二进制交付。

## 快速开始

```bash
cp config.example.toml config.toml
# 编辑 config.toml，至少把 auth.api_key 改成你自己的密钥
make run
```

另开一个终端：

```bash
curl -sS -D - http://127.0.0.1:8080/health
curl -sS -D - http://127.0.0.1:8080/ready
curl -N --max-time 2 \
  -H "Authorization: Bearer change-me-local" \
  -H "X-Request-Id: demo-sse-01" \
  http://127.0.0.1:8080/events
```

`config.toml` 与 `data/` 不进仓库。一条命令拉起容器（数据卷与开发配置在 `deploy/`）：

```bash
docker compose up --build
```

若本机 8080 已被占用，先改 `deploy/config.toml` 的 `listen` 与 `compose.yaml` 的端口映射。示例配置里的密钥都是开发值，换掉再用。

## 配置

配置来自 TOML 文件，`-config` 指定路径（默认 `config.toml`）。本服务不从环境变量读取监听地址、数据目录或 API Key。

| 键                       | 说明                                                                          |
| ------------------------ | ----------------------------------------------------------------------------- |
| `listen`                 | 监听地址，例如 `127.0.0.1:8080` / `0.0.0.0:8080`                              |
| `data_dir`               | 数据目录；SQLite 文件为 `<data_dir>/wallpaper.db`                             |
| `timezone`               | 进程时区，必须在 TOML 中显式设置（示例值为 `Asia/Shanghai`；缺失会启动失败） |
| `rate_limit_per_minute`  | 按 IP 限流；`0` 关闭，局域网调用建议保持正数                                  |
| `allowed_origins`        | CORS 白名单；空列表表示不带 `Origin` 的请求放行、带 `Origin` 的请求按列表判断 |
| `[auth] api_key`         | 受保护接口的 Bearer 密钥                                                      |
| `[log] level` / `format` | 日志级别与格式（`json`）                                                      |

## 接口

受保护接口需要 `Authorization: Bearer <api_key>`。未实现的业务路由统一返回：

```json
{ "code": "not_implemented", "message": "功能尚未实现", "details": { "path": "/wallpapers" } }
```

| 方法         | 路径                       | 现状                        |
| ------------ | -------------------------- | --------------------------- |
| GET          | `/health`                  | 存活检查，公开              |
| GET          | `/ready`                   | 数据库可探测，公开          |
| GET          | `/events`                  | SSE；连上后发送一条 `ready` |
| GET / POST   | `/wallpapers`              | 501                         |
| GET / DELETE | `/wallpapers/{id}`         | 501                         |
| PUT / GET    | `/wallpapers/{id}/package` | 501                         |
| GET / PUT    | `/displays`                | 501                         |
| GET / PUT    | `/playback/{displayId}`    | 501                         |

响应头 `X-Request-Id` 与日志里的 `requestId` 是同一个值。调用方可以传入 8 到 64 位的字母、数字、`-` 或 `_`；未传时由服务生成。

请求链路固定为：`requestId` → CORS → 按 IP 限流 → 访问日志 → 路由（公开健康检查 / API Key 保护的业务与 SSE）。鉴权与限流只挂在这条链路上，新增模块不要各自再写一套。

## 构建与测试

```bash
make test        # go test ./...
make lint        # gofmt 检查 + go vet ./...
make build       # go build -trimpath -o bin/wallpaperd ./cmd/wallpaperd
```

CI（`.github/workflows/ci.yml`）在 push / pull request 上依次执行 `gofmt`、`go vet`、`go test` 与构建。

## 部署

**systemd**：二进制放到 `/usr/local/bin/wallpaperd`，配置放到 `/etc/wallpaper/config.toml`，使用 `deploy/wallpaperd.service` 为 `wallpaper` 用户拉起常驻进程。

**Docker**：`docker compose up --build` 使用 `deploy/Dockerfile`，数据卷 `wallpaper-data` 挂到 `/data`，`deploy/config.toml` 只读挂到 `/etc/wallpaper/config.toml`。

两种方式二选一；对外暴露时请先修改 `api_key` 并限制可访问的来源。

## 目录与约定

```
cmd/wallpaperd      进程入口
internal/app        组装与启停
internal/config     TOML 配置
internal/logx       日志与请求元数据
internal/httpapi    路由集线与中间件
internal/respond    统一错误体
internal/store      SQLite 与迁移
internal/cache      进程内短缓存
internal/modules/   业务模块（handler.go 只做 HTTP，service.go 不引用 net/http）
```

- 模块之间不互读对方的表，共享存储只经 `internal/store`。
- 业务写入使用软删除。
- 日志统一走 `logx`，不要用裸 `fmt.Print`。
- 新增重量级依赖前先对照 `docs/project-principles.md` 的构建基线。
- 行为、接口、目录或依赖的改动走「计划 → 确认 → 执行 → 验证」。

## 许可

本项目原创源码与文档采用 [PolyForm Noncommercial License 1.0.0](LICENSE)：个人使用、研究、教育、非营利组织与政府机构使用均为许可用途；**商业使用需另行取得授权**（请通过 GitHub 议题联系维护者）。

第三方依赖保留各自许可（见 `go.mod` 与随附的许可文件），本许可不限制这些许可授予的权利，包括这些许可允许的商业使用。
