# Roadmap

## Core v0.1

- [x] `http.Handler` compatible app
- [x] Express/Fiber-like method helpers
- [x] Middleware chain
- [x] Route groups
- [x] Path params and wildcards
- [x] `net/http` middleware interop
- [x] `Recover` and `BodyLimit`
- [x] HTTP/2 compatibility through `net/http`
- [x] HTTP `QUERY` method (RFC 10008)
- [x] Response tracking (committed, status, bytes written)
- [x] Response body capture opt-in
- [x] Safe header assignment (`http.Header.Set`)
- [x] Lazy `http.MaxBytesReader` body enforcement
- [x] Route validation (syntax, duplicate, structural conflict, nil handler)
- [x] App freeze on first `ServeHTTP`
- [x] `Listen` returns `error`
- [x] Single `HandlerFunc` API
- [x] Error masking and `ErrorObserver`
- [x] Unified error callbacks (`*Request`, `*Response`, `error`)

## Candidates for the next release

These are open proposals. Check the linked discussion before starting work.

- [Path-scoped middleware](https://github.com/go-golpher/golpher/issues/8)
- [Nested route groups](https://github.com/go-golpher/golpher/issues/9)
- [Matched route pattern metadata for observability](https://github.com/go-golpher/golpher/issues/10)
- [First-party logging, request ID and CORS middleware](https://github.com/go-golpher/golpher/issues/12)
- [Wildcard behavior and edge cases](https://github.com/go-golpher/golpher/issues/11)
- [Middleware behavior on unmatched routes](https://github.com/go-golpher/golpher/issues/22)

## Longer-term ideas

- Streaming helpers while preserving `http.Flusher`
- More response helpers: file, download, HTML
- Request binding helpers for form, headers, and params
- Benchmarks against Gin, Fiber, Chi, and Zinc
- Optional HTTP/3 adapter investigation
