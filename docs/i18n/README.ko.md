<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../assets/golpher-dark.svg">
    <img src="../assets/golpher-light.svg" width="440" alt="Golpher">
  </picture>
</p>

<p align="center"><a href="../../README.md">English</a> · <a href="README.pt-BR.md">Português</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.es.md">Español</a> · <a href="README.ru.md">Русский</a> · <strong>한국어</strong></p>

<p align="center"><strong>Go 표준 HTTP 서버에서 사용하는 Express 스타일 라우팅.</strong></p>

Golpher는 외부 의존성이 없는 Go 웹 프레임워크입니다. 경로에 매개변수를 지정하고 핸들러에서 오류를 반환하거나 JSON 응답을 보낼 수 있습니다. 앱이 `http.Handler`를 구현하므로 기존 서버와 미들웨어, `httptest` 기반 테스트를 그대로 사용할 수 있습니다.

> [!WARNING]
> v1 출시 전까지 공개 API가 변경될 수 있습니다. 업데이트하기 전에 마이그레이션 가이드를 확인하세요.

## 빠른 시작

Go 1.23.6 이상에서 모듈을 만드세요.

```sh
mkdir hello-golpher && cd hello-golpher
go mod init example.com/hello-golpher
go get github.com/go-golpher/golpher@v0.1.0
```

아래 코드를 `main.go`로 저장하세요.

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

`go run .`을 실행한 다음 다른 터미널에서 요청을 보내세요.

```sh
curl http://127.0.0.1:8080/hello/Ada
```

예상 응답

```json
{"hello":"Ada"}
```

## 다음 단계

[라우팅](../routing.md) · [오류 처리](../error-handling.md) · [테스트](../testing.md) · [마이그레이션](../migration.md)

[기여 방법](../../CONTRIBUTING.md) · [처음 기여하기 좋은 이슈](https://github.com/go-golpher/golpher/contribute) · [영문 문서](../../README.md#documentation) · [MIT](../../LICENSE)

<!-- source: 863299e62bfd0c885d93f0074fe9d93b909c8d2dfc8ab37d3a313d6dd2668d56 -->
