<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../assets/golpher-dark.svg">
    <img src="../assets/golpher-light.svg" width="440" alt="Golpher">
  </picture>
</p>

<p align="center"><a href="../../README.md">English</a> · <a href="README.pt-BR.md">Português</a> · <strong>简体中文</strong> · <a href="README.ja.md">日本語</a> · <a href="README.es.md">Español</a> · <a href="README.ru.md">Русский</a> · <a href="README.ko.md">한국어</a></p>

<p align="center"><strong>Express 风格的路由，基于 Go 标准库的 HTTP 接口。</strong></p>

Golpher 是一个不依赖第三方库的 Go Web 框架。你可以定义带参数的路由，在处理函数中返回错误，并直接发送 JSON 响应。应用实现了 `http.Handler` 接口，可以复用已有的服务器、中间件和 `httptest` 测试。

> [!WARNING]
> 在 v1 发布前，公共 API 可能发生变化。升级前请阅读迁移指南。

## 快速开始

使用 Go 1.23.6 或更高版本创建模块。

```sh
mkdir hello-golpher && cd hello-golpher
go mod init example.com/hello-golpher
go get github.com/go-golpher/golpher@v0.1.0
```

将以下代码保存为 `main.go`。

```go
package main

import (
	"log"
	"net/http"

	"github.com/go-golpher/golpher"
)

func main() {
	app := golpher.New()

	app.GET("/hello/:name", func(req *golpher.Request, res *golpher.Response) error {
		return res.JSON(map[string]string{"hello": req.Param("name")})
	})

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", app))
}
```

运行 `go run .`，然后在另一个终端中发送请求。

```sh
curl http://127.0.0.1:8080/hello/Ada
```

预期响应

```json
{"hello":"Ada"}
```

## 继续阅读

[路由](../routing.md) · [错误处理](../error-handling.md) · [测试](../testing.md) · [迁移指南](../migration.md)

[贡献指南](../../CONTRIBUTING.md) · [适合新手的任务](https://github.com/go-golpher/golpher/contribute) · [英文文档](../../README.md#documentation) · [MIT](../../LICENSE)

<!-- source: 863299e62bfd0c885d93f0074fe9d93b909c8d2dfc8ab37d3a313d6dd2668d56 -->
