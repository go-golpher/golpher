<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/golpher-dark.svg">
    <img src="docs/assets/golpher-light.svg" width="440" alt="Golpher">
  </picture>
</p>

<p align="center"><strong>English</strong> · <a href="docs/i18n/README.pt-BR.md">Português</a> · <a href="docs/i18n/README.zh-CN.md">简体中文</a> · <a href="docs/i18n/README.ja.md">日本語</a> · <a href="docs/i18n/README.es.md">Español</a> · <a href="docs/i18n/README.ru.md">Русский</a> · <a href="docs/i18n/README.ko.md">한국어</a></p>

<p align="center">
  <strong>Express-style routing. Standard Go HTTP.</strong><br>
  A small web framework built on <code>net/http</code> with zero external dependencies.
</p>

<p align="center">
  <a href="https://github.com/go-golpher/golpher/actions/workflows/ci.yml"><img src="https://github.com/go-golpher/golpher/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://pkg.go.dev/github.com/go-golpher/golpher"><img src="https://pkg.go.dev/badge/github.com/go-golpher/golpher.svg" alt="Go Reference"></a>
  <a href="https://github.com/go-golpher/golpher/releases"><img src="https://img.shields.io/github/v/release/go-golpher/golpher" alt="Latest release"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.23.6%2B-007D9C" alt="Go 1.23.6+"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-2256A5" alt="MIT"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> · <a href="#documentation">Documentation</a> · <a href="https://pkg.go.dev/github.com/go-golpher/golpher">API reference</a> · <a href="ROADMAP.md">Roadmap</a> · <a href="#contributing">Contribute</a>
</p>

## Why Golpher?

Define routes with named parameters, return errors from handlers and write JSON in one call. The whole app implements `http.Handler`, so you can run it on your existing Go server, wrap it in standard middleware and test it with `httptest`.

> [!WARNING]
> Golpher is pre-v1. Public APIs may change. For production workloads, use a stable framework or Go’s standard library. See the [migration guide](docs/migration.md) before upgrading.

## Quick start

With Go 1.23.6 or later, create a small application.

```sh
mkdir hello-golpher && cd hello-golpher
go mod init example.com/hello-golpher
go get github.com/go-golpher/golpher@v0.1.0
```

Save this as `main.go`.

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

Run `go run .` and try the route from a second terminal.

```sh
curl http://127.0.0.1:8080/hello/Ada
```

```json
{"hello":"Ada"}
```

## Use your existing Go code

Already have a server? Mount Golpher under one prefix. The handler above will respond at `/api/hello/Ada` while the rest of your routes stay on the original mux.

```go
mux := http.NewServeMux()
mux.Handle("/api/", http.StripPrefix("/api", app))
log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
```

Use this block **in place of** the last line in `main`. Register all routes and middleware before the first request.

| If you need to… | Use |
| --- | --- |
| Group routes or match nested paths | [Groups, named parameters and wildcards](docs/routing.md) |
| Send a read-only query with a request body | [HTTP QUERY](docs/query.md) |
| Reuse standard middleware | [`app.UseHTTP`](docs/middleware.md) |
| Mount an existing handler inside Golpher | [`golpher.FromHTTPHandler`](docs/interoperability.md) |
| Observe failures without exposing internal errors | [Error observers and handlers](docs/error-handling.md) |
| Test an endpoint without opening a port | [`httptest` examples](docs/testing.md) |

## Documentation

[FAQ](docs/FAQ.md) · [ServeMux comparison](docs/COMPARISON.md) · [Architecture](docs/ARCHITECTURE.md) · [Benchmarks](docs/BENCHMARKS.md) · [Changelog](CHANGELOG.md) · [Support](SUPPORT.md) · [Brand assets](docs/BRANDING.md)

**From a clone** — run the [graceful shutdown example](examples/graceful-shutdown/README.md) to see an in-flight request finish after Ctrl+C.

- [Getting started](docs/getting-started.md)
- [Principles and architecture](docs/principles.md)
- [Routing](docs/routing.md)
- [QUERY method (RFC 10008)](docs/query.md)
- [Middleware](docs/middleware.md)
- [Request and response](docs/request-response.md)
- [Error handling](docs/error-handling.md)
- [Interoperability with net/http](docs/interoperability.md)
- [Deployment and protocols](docs/deployment.md)
- [Testing](docs/testing.md)
- [Quality](docs/quality.md)
- [Migration guide](docs/migration.md)


<details>
<summary>Upgrading from v0.0.x</summary>

| Change | Migration |
|---|---|
| `Handler`, `ContextHandlerFunc`, `RawHandlerFunc`, `Ctx`, `Context` removed. Single `HandlerFunc`. | Replace `Handler`/`ContextHandlerFunc` handlers with `func(*Request, *Response) error`. Replace `RawHandlerFunc` with `FromHTTPHandlerFunc`. |
| `App.Get`/`Post`/`Put`/`Patch`/`Delete` (`Handler` variants), `HandleCtx`, `HandleContext`, `Raw` removed. | Use `App.Handle` or the uppercase verb shorthands (`GET`, `POST`, ...) with `HandlerFunc`. |
| Error callbacks receive `(*Request, *Response, error)`. | Update `ErrorHandler` and `ErrorObserver` signatures. |
| `res.Status(code)` renamed to `res.SetStatus(code)`. `res.Status()` now reports the effective status. | Replace all `res.Status(code)` calls with `res.SetStatus(code)`. |
| `Request.Body()` returns `([]byte, error)`. | Replace `req.Body().Bytes()` with `req.Body()`, `req.Body().JSON(v)` with `req.BodyJSON(v)`. |
| `DisableResponseBodyCapture` replaced by `EnableResponseBodyCapture` (default false). | Remove `DisableResponseBodyCapture`; add `EnableResponseBodyCapture: true` if capture is needed. |
| `App.Listen()` returns `error`. | Handle the error: `if err := app.Listen(); err != nil { ... }`. |
| `App.Config`, `App.Router`, `App.ErrorHandler` no longer exported. | Supply configuration through `AppConfig` to `New`. |
| Route/middleware registration after first `ServeHTTP` panics. | Register all routes before serving. |
| Invalid, duplicate, or conflicting route patterns panic at registration. | Fix invalid patterns; see `docs/routing.md`. |
| Unknown errors masked: generic `500` body. | Use `ErrorObserver` to inspect original errors. |
| Default request body limit: 1 MiB. | Set `MaxRequestBodyBytes` to adjust or `-1` to disable. |
| `req.NewError` / `ctx.NewError` removed. | Use `ErrorGolpher{Code: status, Message: msg}`. |
| `BodyLimit` middleware is lazy (no eager read). | Behaviour unchanged for calls through `req.Body()`. |

For detailed migration patterns, see [docs/migration.md](docs/migration.md).

</details>

## Contributing

[Good first issues](https://github.com/go-golpher/golpher/contribute) · [Help wanted](https://github.com/go-golpher/golpher/issues?q=is%3Aissue+is%3Aopen+label%3A%22help+wanted%22)

Read the [contribution guide](CONTRIBUTING.md) and [roadmap](ROADMAP.md). For a first contribution, try adding a small test for a routing edge case or a runnable example to a guide. Include the request, expected result and actual result in [bug reports](https://github.com/go-golpher/golpher/issues/new).

[CI][ci-url] · [Coverage][coverage-url] · [Codecov][codecov-url] · [Govulncheck][govulncheck-url] · [Go Report Card][goreport-url] · [Security policy](SECURITY.md)

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=go-golpher/golpher&type=Date&theme=dark)](https://star-history.com/#go-golpher/golpher&Date)

## License

[MIT](LICENSE). Golpher draws inspiration from [Fiber](https://github.com/gofiber/fiber), [Express](https://expressjs.com/), [Gin](https://github.com/gin-gonic/gin) and [Zinc](https://github.com/zinclabs/zinc).

[ci-url]: https://github.com/go-golpher/golpher/actions/workflows/ci.yml
[coverage-url]: https://github.com/go-golpher/golpher/actions/workflows/coverage.yml
[codecov-url]: https://codecov.io/gh/go-golpher/golpher
[govulncheck-url]: https://github.com/go-golpher/golpher/actions/workflows/govulncheck.yml
[goreport-url]: https://goreportcard.com/report/github.com/go-golpher/golpher

