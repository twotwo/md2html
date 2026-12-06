---
aliases: Markdown Demo
line-chars: 20
---
# md2html 演示

这是一个用 [goldmark](https://github.com/yuin/goldmark) 渲染的 **Markdown** 文件。
修改本文件后刷新浏览器即可看到新内容——服务端每次请求都会重新读取文件。

## 特性

- GFM 表格、任务列表、删除线、自动链接
- 标题自动生成锚点（支持中文）
- 相对路径的图片和链接直接可用
- 可选的自定义 CSS
- 内置深色模式（跟随系统设置）

## 任务列表

- [x] 解析 Markdown
- [x] 启动 HTTP 服务
- [ ] 喝杯咖啡

---
## 表格

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--css` | 无 | 自定义 CSS 文件 |
| `--port` | `8080` | 监听端口 |
| `--host` | `127.0.0.1` | 监听地址 |

## callout

> [!NOTE] Title
> Contents

## 代码

```go
package main

import "fmt"

func main() {
    fmt.Println("hello, md2html")
}
```

## 链接

- [项目仓库](https://github.com/twotwo/md2html)
- 裸链接自动识别：https://goldmark.org

> 提示：按 Ctrl-C 可优雅退出服务。
