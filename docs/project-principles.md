# 项目原则

- 生成日期：2026-09-28
- 项目主题：壁纸控制服务站。对局域网和本机代理提供壁纸库、播放会话和包文件接口，不渲染桌面。
- 核心受众（Q2）：自己先用起来，接口形状保持可被别的播放器调用。
- 性能红线（附录 A）：API P50 < 50ms，P95 < 100ms，P99 < 500ms，单次数据库查询 < 50ms。本仓库没有页面，Web Vitals 不适用。

## 已拍板

| 决策 | 内容 | 来源 |
|---|---|---|
| 服务边界 | 控制面 + 资产收发。不解码、不画桌面、不启动壁纸进程 | 用户 |
| 调用方 | 本机代理为主，局域网可调 | 用户 |
| 包类型 | video / web / scene / application 都登记，只存不解 | 用户 |
| 会话 | 屏绑定 + play/pause/stop/mute + 动态属性。不含配置档 | 用户 |
| 显示器 | 代理上报，服务只保存 | 用户 |
| 状态推送 | SSE | 用户 |
| 认证 | 配置文件中的 API Key，无用户账号 | 用户，偏离 Q52 |
| 包存储 | 先放服务本机磁盘 | 用户，偏离 Q55 对象存储默认 |
| 后端 | 模块化单体 | 用户，Q6 |
| 部署 | 常驻进程；开发用 Compose 拉起；另附 systemd 单元 | 用户写的 service |
| 配置 | TOML 文件 | 用户，偏离 Q 默认的 .env |
| 时区 | Asia/Shanghai | Q40 |
| API | 资源式，不在 URL 里做版本，错误体 `{code,message,details}` | Q30 Q31 Q33 |
| 删除 | 软删除（业务落地时执行，骨架尚未写业务表） | Q36 |
| 日志 | `slog` JSON，字段含 timestamp、level、msg、module、requestId | Q72 |

没有页面，所以 UI 风格、SSR、组件库、国际化页面文案不落地。接口错误消息用中文。

## Q73 选型记录（2026-09-28）

选 Go 标准库 `net/http` + `slog` + `modernc.org/sqlite` + `pelletier/go-toml/v2`。

采用理由：

- 2026 年 Go 1.22 之后的 `ServeMux` 已支持方法和路径参数，小型 API 不必再上 Gin/Echo/Fiber。Chi 仍是路由分组变多时的升级路径，处理函数签名不用改。
- SQLite 优先、纯 Go 驱动便于打出不依赖 CGO 的二进制。`modernc.org/sqlite` v1.59.0 仍在发布。
- 配置用 TOML，`go-toml` v2 是当前维护中的小库。

淘汰：

- Gin / Echo / Fiber：自带 context，中间件不能直接复用标准库，这个服务用不上那些绑定功能。
- CGO 的 `mattn/go-sqlite3`：静态交付和交叉编译更重。
- Postgres、对象存储、ORM：本机单进程、磁盘暂存，现在引入不划算。

证据：

- https://abrarqasim.com/blog/go-web-frameworks-2026-the-one-i-actually-ship/
- https://goilerplate.com/blog/best-go-saas-stack-2026
- https://www.calhoun.io/go-servemux-vs-chi/
- https://taqnihub.com/blog/production-http-server-go

## Q71 构建基线（2026-09-28，本机 Go 1.27.1）

| 项 | 实测 |
|---|---|
| 直接依赖 | 2（go-toml、modernc.org/sqlite） |
| 模块图 | 27 |
| 增量构建 | 0.62s |
| `go build -a` | 10.1s |

模块图的体积主要来自纯 Go SQLite。这是为了无 CGO 二进制付出的编译成本，新增依赖前先对照这张表。

## 骨架明确不做

壁纸登记、包上传下载、显示器上报、播放状态写入、业务事件推送。这些路由已挂上，当前返回 `501 not_implemented`。SSE 只发送一条 `ready`，用来把 requestId 从入口串到推送通道。
