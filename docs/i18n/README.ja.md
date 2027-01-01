<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../assets/golpher-dark.svg">
    <img src="../assets/golpher-light.svg" width="440" alt="Golpher">
  </picture>
</p>

<p align="center"><a href="../../README.md">English</a> · <a href="README.pt-BR.md">Português</a> · <a href="README.zh-CN.md">简体中文</a> · <strong>日本語</strong> · <a href="README.es.md">Español</a> · <a href="README.ru.md">Русский</a> · <a href="README.ko.md">한국어</a></p>

<p align="center"><strong>Express 風のルーティングを Go 標準の HTTP サーバーで。</strong></p>

Golpher は外部依存のない Go の Web フレームワークです。パラメータ付きのルートを定義し、ハンドラーからエラーや JSON レスポンスを返せます。アプリは `http.Handler` を実装しているので、既存のサーバーやミドルウェア、`httptest` を使ったテストをそのまま利用できます。

> [!WARNING]
> v1 までは公開 API が変更されることがあります。更新前に移行ガイドをご確認ください。

## クイックスタート

Go 1.23.6 以降でモジュールを作成します。

```sh
mkdir hello-golpher && cd hello-golpher
go mod init example.com/hello-golpher
go get github.com/go-golpher/golpher@v0.1.0
```

次のコードを `main.go` に保存します。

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

`go run .` で起動し、別のターミナルからリクエストを送ります。

```sh
curl http://127.0.0.1:8080/hello/Ada
```

期待されるレスポンス

```json
{"hello":"Ada"}
```

## 次のステップ

[ルーティング](../routing.md) · [エラー処理](../error-handling.md) · [テスト](../testing.md) · [移行ガイド](../migration.md)

[貢献ガイド](../../CONTRIBUTING.md) · [初めての貢献向けの課題](https://github.com/go-golpher/golpher/contribute) · [英語のドキュメント](../../README.md#documentation) · [MIT](../../LICENSE)

<!-- source: 863299e62bfd0c885d93f0074fe9d93b909c8d2dfc8ab37d3a313d6dd2668d56 -->
