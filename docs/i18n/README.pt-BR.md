<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../assets/golpher-dark.svg">
    <img src="../assets/golpher-light.svg" width="440" alt="Golpher">
  </picture>
</p>

<p align="center"><a href="../../README.md">English</a> · <strong>Português</strong> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.es.md">Español</a> · <a href="README.ru.md">Русский</a> · <a href="README.ko.md">한국어</a></p>

<p align="center"><strong>Rotas no estilo Express com o HTTP padrão do Go.</strong></p>

O Golpher é um framework web em Go sem dependências externas. Defina rotas com parâmetros, retorne erros dos handlers e responda em JSON. Como a aplicação implementa `http.Handler`, você pode manter seu servidor, seus middlewares e os testes com `httptest`.

> [!WARNING]
> A API pode mudar antes da versão 1. Consulte o guia de migração antes de atualizar.

## Primeiros passos

Com Go 1.23.6 ou mais recente, crie um módulo.

```sh
mkdir hello-golpher && cd hello-golpher
go mod init example.com/hello-golpher
go get github.com/go-golpher/golpher@v0.1.0
```

Salve o código em `main.go`.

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

Execute `go run .` e faça a requisição em outro terminal.

```sh
curl http://127.0.0.1:8080/hello/Ada
```

Resposta esperada

```json
{"hello":"Ada"}
```

## Próximos passos

[Rotas](../routing.md) · [Tratamento de erros](../error-handling.md) · [Testes](../testing.md) · [Migração](../migration.md)

[Como contribuir](../../CONTRIBUTING.md) · [Boas primeiras tarefas](https://github.com/go-golpher/golpher/contribute) · [Documentação em inglês](../../README.md#documentation) · [MIT](../../LICENSE)

<!-- source: 863299e62bfd0c885d93f0074fe9d93b909c8d2dfc8ab37d3a313d6dd2668d56 -->
