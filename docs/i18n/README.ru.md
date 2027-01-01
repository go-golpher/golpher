<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../assets/golpher-dark.svg">
    <img src="../assets/golpher-light.svg" width="440" alt="Golpher">
  </picture>
</p>

<p align="center"><a href="../../README.md">English</a> · <a href="README.pt-BR.md">Português</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.es.md">Español</a> · <strong>Русский</strong> · <a href="README.ko.md">한국어</a></p>

<p align="center"><strong>Маршрутизация в стиле Express на базе стандартного HTTP-сервера Go.</strong></p>

Golpher — веб-фреймворк для Go без внешних зависимостей. Он позволяет объявлять маршруты с параметрами, возвращать ошибки из обработчиков и отправлять ответы в формате JSON. Приложение реализует интерфейс `http.Handler`, поэтому можно использовать существующий сервер, промежуточные обработчики и тесты на `httptest`.

> [!WARNING]
> До выхода версии 1 публичный API может измениться. Перед обновлением прочитайте руководство по миграции.

## Быстрый старт

Создайте модуль с помощью Go 1.23.6 или более новой версии.

```sh
mkdir hello-golpher && cd hello-golpher
go mod init example.com/hello-golpher
go get github.com/go-golpher/golpher@v0.1.0
```

Сохраните код в файле `main.go`.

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

Запустите `go run .` и отправьте запрос из другого терминала.

```sh
curl http://127.0.0.1:8080/hello/Ada
```

Ожидаемый ответ

```json
{"hello":"Ada"}
```

## Что дальше

[Маршрутизация](../routing.md) · [Обработка ошибок](../error-handling.md) · [Тестирование](../testing.md) · [Миграция](../migration.md)

[Как внести вклад](../../CONTRIBUTING.md) · [Задачи для новичков](https://github.com/go-golpher/golpher/contribute) · [Документация на английском](../../README.md#documentation) · [MIT](../../LICENSE)

<!-- source: 863299e62bfd0c885d93f0074fe9d93b909c8d2dfc8ab37d3a313d6dd2668d56 -->
