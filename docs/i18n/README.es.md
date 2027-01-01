<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../assets/golpher-dark.svg">
    <img src="../assets/golpher-light.svg" width="440" alt="Golpher">
  </picture>
</p>

<p align="center"><a href="../../README.md">English</a> · <a href="README.pt-BR.md">Português</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <strong>Español</strong> · <a href="README.ru.md">Русский</a> · <a href="README.ko.md">한국어</a></p>

<p align="center"><strong>Rutas al estilo de Express con el servidor HTTP estándar de Go.</strong></p>

Golpher es un framework web de Go sin dependencias externas. Permite definir rutas con parámetros, devolver errores desde los manejadores y responder en JSON. Como la aplicación implementa `http.Handler`, puedes conservar tu servidor, tus middlewares y tus pruebas con `httptest`.

> [!WARNING]
> La API pública puede cambiar antes de la versión 1. Consulta la guía de migración antes de actualizar.

## Inicio rápido

Crea un módulo con Go 1.23.6 o posterior.

```sh
mkdir hello-golpher && cd hello-golpher
go mod init example.com/hello-golpher
go get github.com/go-golpher/golpher@v0.1.0
```

Guarda el código en `main.go`.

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

Ejecuta `go run .` y envía la petición desde otra terminal.

```sh
curl http://127.0.0.1:8080/hello/Ada
```

Respuesta esperada

```json
{"hello":"Ada"}
```

## Siguientes pasos

[Rutas](../routing.md) · [Manejo de errores](../error-handling.md) · [Pruebas](../testing.md) · [Migración](../migration.md)

[Cómo contribuir](../../CONTRIBUTING.md) · [Tareas para principiantes](https://github.com/go-golpher/golpher/contribute) · [Documentación en inglés](../../README.md#documentation) · [MIT](../../LICENSE)

<!-- source: 863299e62bfd0c885d93f0074fe9d93b909c8d2dfc8ab37d3a313d6dd2668d56 -->
