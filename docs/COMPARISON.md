# Choosing between ServeMux and Golpher

Both fit inside a Go HTTP server. Start with the smallest change that solves a problem in your app.

| Decision | Go 1.23 ServeMux | Golpher |
| --- | --- | --- |
| Named path | `GET /users/{id}` and `r.PathValue("id")` | `app.GET` with `/users/:id` and `req.Param("id")` |
| Handler | Receive an HTTP writer and request | Receive request and response wrappers and return an error |
| JSON | Set headers and encode through the writer | Return `res.JSON(value)` |
| Error policy | Define it in handlers or wrappers | Configure an error handler and observer |
| Adding routes | Register handlers on a mux | Finish registration before the first request |
| Dependencies | Standard library only | Golpher module, no external runtime dependencies |

Keep ServeMux if plain handlers already express your needs. Try Golpher on one prefix if grouped middleware, JSON responses and shared error handling remove repetitive code. Before migrating, compare your tests for trailing slashes, method mismatches and wildcard behavior. See [migration](migration.md) and [benchmark methodology](BENCHMARKS.md).
