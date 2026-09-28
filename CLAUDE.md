# wallpaper 代理规则

技术决策以 [docs/project-principles.md](docs/project-principles.md) 为准。改架构、加依赖、改链路之前先读那份文档。

## 技术决策摘要

| 项 | 选择 |
|---|---|
| 语言 | Go 1.25+ |
| HTTP | 标准库 `net/http` |
| 日志 | `slog` JSON，`requestId` 贯穿 HTTP 与 SSE |
| 数据库 | SQLite，`modernc.org/sqlite`，文件在 `data_dir/wallpaper.db` |
| 配置 | TOML，`-config` 指定，默认 `config.toml` |
| 认证 | `Authorization: Bearer` API Key |
| 推送 | `GET /events` SSE |
| 部署 | 单进程；`docker compose up --build`；`deploy/wallpaperd.service` |

## 命令

- 测试：`make test` 或 `go test ./...`
- Lint：`make lint`（`gofmt` + `go vet`）
- 构建：`make build`
- 运行：`make run`

## 计划先行

行为、接口、目录或依赖的改动走：计划 → 确认 → 执行 → 验证。验证时看受影响的调用方和测试，不只看编译通过。大改动前用 `codemap blast-radius --ref main .` 看影响面。跨会话交接用 `codemap handoff .`。查结构优先用 codemap，而不是把整个仓库扫一遍。

## 文件拆分

Go 常规布局，不使用 `src/`。

- `cmd/wallpaperd`：进程入口
- `internal/app`：组装与启停
- `internal/config`：TOML
- `internal/logx`：日志与请求元数据
- `internal/httpapi`：路由集线与中间件
- `internal/respond`：错误体
- `internal/store`：SQLite 与迁移
- `internal/cache`：进程内短缓存
- `internal/modules/<name>/handler.go`：HTTP
- `internal/modules/<name>/service.go`：业务，不引用 `net/http`

一个模块一段职责。新增业务时在对应模块里加文件，不要把 SQL 写进 handler。

## 链路

HTTP：

1. `requestIDMiddleware` 写入 `X-Request-Id` 和请求元数据
2. CORS 岔路口：无 `Origin` 放行；`Origin` 不在 `allowed_origins` 则 403
3. 按 IP 限流，`rate_limit_per_minute = 0` 时关闭
4. 访问日志
5. 路由岔路口（`internal/httpapi/router.go`）
   - 公开：`GET /health`、`GET /ready`
   - 受保护：API Key 通过后进入资产、显示器、播放、推送

SSE：受保护分支进入 `notify.Events`，记录连接、发送 `ready`（data 里带同一个 `requestId`）、等待断开、记录断开，然后访问日志打出这一次请求。

业务实现替换各模块 `guard` 的未实现返回。不要在路由之外再写一套鉴权或限流。

## 岔路口

| 位置 | 分支 |
|---|---|
| `internal/httpapi/router.go` | 公开健康检查 / 需 API Key 的业务与 SSE |
| `corsMiddleware` | 无 Origin、允许的 Origin、拒绝的 Origin |
| `apiKeyMiddleware` | 通过 / 拒绝 |
| `rateLimitMiddleware` | 通过 / 拒绝 |

新的分流加在这些节点上，并更新本文件。不要在各个 handler 里各写一遍 API Key 判断。

## 修改纪律

- 新功能先判断走现有链路还是新链路。新链路要补到上面两节。
- 模块之间不互相读对方的表。共享存储只经过 `internal/store`。
- 新增重量级依赖前对照 `docs/project-principles.md` 的构建基线。
- 日志走 `logx`，不要用裸 `fmt.Print` 或标准库默认 logger 打业务过程。
- 业务写入使用软删除。骨架阶段还没有业务表。
