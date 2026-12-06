# md2html

一个本地 Markdown 预览服务：传入一个 markdown 文件（可选 CSS、可选端口），启动 HTTP 服务，在浏览器里看渲染结果。解析使用 [goldmark](https://github.com/yuin/goldmark)，启用 GFM（表格、任务列表、删除线、自动链接）。

## 快速开始

```bash
# 默认监听 127.0.0.1:8080
go run ./cmd/md2html README.md

# 自定义 CSS 和端口
go run ./cmd/md2html --css examples/demo.css --port 9000 examples/demo.md

# 允许局域网访问
go run ./cmd/md2html --host 0.0.0.0 -p 8080 doc/article.md
```

浏览器打开 `http://127.0.0.1:8080/`。每次请求都会重新读取 markdown 和 CSS 文件，保存后刷新浏览器即可看到更新。按 `Ctrl-C` 优雅退出。

### 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `<markdown 文件>` | 必填 | 要渲染的文件，位置参数 |
| `-c, --css <路径>` | 内置样式 | 自定义 CSS 文件 |
| `-p, --port <端口>` | `8080` | 监听端口，`0` 表示随机端口 |
| `-H, --host <地址>` | `127.0.0.1` | 监听地址 |
| `-t, --title <标题>` | 文件名 | 页面标题 |
| `--version` | - | 显示版本 |
| `-h, --help` | - | 显示帮助 |

### HTTP 路由

| 路径 | 说明 |
| --- | --- |
| `/` | 渲染后的 HTML 页面 |
| `/style.css` | 自定义 CSS；未指定时返回内置样式（已编译进二进制） |
| `/healthz` | 健康检查，返回 `ok` |
| 其他路径 | markdown 文件所在目录下的静态文件，用于图片、附件等相对路径引用 |

原始 HTML 默认被 goldmark 忽略（不执行脚本）。

### Callout（提示卡片）

引用块首行写 `[!类型] 标题`，即可渲染成一张卡片：

```markdown
> [!NOTE] Title
> Contents
```

支持 `NOTE`、`TIP`、`IMPORTANT`、`WARNING`、`CAUTION`（大小写不敏感）。标题可省略，缺省时使用类型名；卡片正文仍可写任意 Markdown。不符合该格式的引用块保持普通 `<blockquote>`。内置样式按类型着色，自定义 CSS 可用 `.callout`、`.callout-title`、`.callout-body` 覆盖。

### Frontmatter 与分页卡片

文件开头的 YAML 风格 frontmatter 会被解析，正文里不再出现这些字段；字段会写入 HTML 的 `<meta name="md2html:字段名">` 和 `<main data-fm-字段名>`：

```markdown
---
aliases: Markdown Demo
line-chars: 20
---
# 正文
```

`line-chars` 必须是 10–200 的整数（非法值回退到 80），同时写入 `<main>` 的 CSS 变量 `--line-chars`，内置与示例 CSS 用它设置正文宽度：`max-width: calc(var(--line-chars, 80) * 1ch)`。自定义 CSS 只要沿用这个变量即可生效。

正文中顶层的 `---` 作为分页符，把前后内容分别包进 `<div class="page">` 卡片；分隔符本身不渲染。没有 `---` 的文档保持原样。可用 `.page` 自定义卡片样式。

## 构建

项目使用 restic 风格的 `build.go`，无需配置 GOPATH，直接用 `go run` 调用：

```bash
go run build.go                 # 构建 ./cmd/md2html，输出 ./md2html
go run build.go -v              # 显示详细过程
go run build.go -T              # 构建并运行 ./... 测试
go run build.go -o dist/md2html # 指定输出路径
go run build.go --goos linux --goarch arm64 -o dist/md2html_linux_arm64
go run build.go --version       # 显示 VERSION + git describe
```

`build.go` 会检查最低 Go 版本（1.24）、做 `-trimpath`、用 `-ldflags` 注入版本（VERSION 文件 + git 描述）、默认关闭 CGO 并剥离符号；`debug` / `profile` tag 会保留符号。版本通过 `main.version` 注入，可用 `md2html --version` 查看。

普通开发也可用 `go build ./cmd/md2html` 和 `go test ./...`。

## CI/CD

| 工作流 | 触发条件 | 内容 |
| --- | --- | --- |
| `.github/workflows/test.yml` | push 到 main/master、PR、手动触发 | Linux/macOS/Windows 构建与测试、race 测试、gofmt、go vet、go mod tidy 校验、6 个平台交叉编译；`analyze` 汇总结果 |
| `.github/workflows/release.yml` | `v*` tag、手动触发 | 校验 VERSION 与 tag 一致，交叉编译 6 个平台二进制，生成 SHA256SUMS，发布 GitHub Release |
| `.github/workflows/docker.yml` | push 到 main/master、`v*` tag、PR、手动触发 | 用 `docker/Dockerfile.release` 构建多架构镜像并推送 GHCR；PR 只构建不推送 |

发布步骤：

```bash
# 1. 更新 VERSION 为 0.2.0 并提交
# 2. 打 tag 并推送
git tag v0.2.0
git push origin v0.2.0
```

## Docker

```bash
# 把包含 md 文件的目录挂到 /data
docker build -t md2html .
docker run --rm -p 8080:8080 -v "$PWD:/data" md2html /data/README.md

# 用环境变量覆盖监听地址与端口
docker run --rm -p 9000:9000 -e MD2HTML_PORT=9000 \
  -v "$PWD:/data" md2html /data/README.md
```

发布镜像由 `docker/Dockerfile.release` 构建，先在与目标架构无关的 builder 中用 `build.go` 交叉编译，再把静态二进制复制进 alpine 运行时镜像（参考 restic 的 `Dockerfile.release`）。

## 目录结构

```
cmd/md2html/          入口、版本变量、服务启停
internal/cli/         命令行解析与校验
internal/render/      goldmark 渲染、中文标题锚点
internal/server/      HTTP 路由、内置 CSS、静态文件
examples/             可直接预览的示例 md/css
docker/               发布镜像与 entrypoint
build.go              restic 风格构建脚本
VERSION               版本号
```

依赖只有 `github.com/yuin/goldmark`。若把仓库迁到别的账号，需要把 `go.mod` 的 module 路径和 `build.go` 中 `config.Namespace` 一起改掉。

## 开发

```bash
go test ./...
go test -race ./...
go vet ./...
go run build.go -T
```
