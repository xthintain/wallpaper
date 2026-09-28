# wallpaper

本机和局域网用的壁纸控制服务。它保存壁纸包和播放会话，通过 HTTP 接口对外提供能力。它不把壁纸画到桌面上。

决策全文见 [docs/project-principles.md](docs/project-principles.md)。

## 快速开始

```bash
cp config.example.toml config.toml
# 编辑 auth.api_key，至少 8 个字符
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

把示例配置里的密钥换成你自己的。`config.toml` 不进仓库。

一条命令拉起容器（数据卷和开发用配置在 `deploy/config.toml`）：

```bash
docker compose up --build
```

本机若已占用 8080，先改 `deploy/config.toml` 的 `listen` 和 `compose.yaml` 的端口映射。

安装成 systemd 服务时使用 `deploy/wallpaperd.service`，二进制放到 `/usr/local/bin/wallpaperd`，配置放到 `/etc/wallpaper/config.toml`。

## 命令

```bash
make test
make lint
make build
```

提交钩子：

```bash
cp scripts/git-hooks/pre-commit scripts/git-hooks/commit-msg .git/hooks/
chmod +x .git/hooks/pre-commit .git/hooks/commit-msg
```

提交说明使用 Conventional Commits，例如 `feat: 登记壁纸包`。

## 接口骨架

受保护接口需要 `Authorization: Bearer <api_key>`。未实现的业务路由返回：

```json
{"code":"not_implemented","message":"功能尚未实现","details":{"path":"/wallpapers"}}
```

| 方法 | 路径 | 现状 |
|---|---|---|
| GET | `/health` | 存活，公开 |
| GET | `/ready` | 数据库可探测，公开 |
| GET | `/events` | SSE，连上后发送 `ready` |
| GET/POST | `/wallpapers` | 501 |
| GET/DELETE | `/wallpapers/{id}` | 501 |
| PUT/GET | `/wallpapers/{id}/package` | 501 |
| GET/PUT | `/displays` | 501 |
| GET/PUT | `/playback/{displayId}` | 501 |

响应头 `X-Request-Id` 与日志里的 `requestId` 是同一个值。调用方可以自己传入 8 到 64 位的字母、数字、`-` 或 `_`。
