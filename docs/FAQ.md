# Frequently asked questions

### Can I adopt Golpher one route at a time?

Yes. Mount the app behind a prefix of a standard Go mux, or wrap an existing handler with `golpher.FromHTTPHandler`. See [interoperability](interoperability.md).

### Why does adding a route panic?

Registration freezes at the first request. Create routes and middleware before serving, including before the first test request. Duplicate or conflicting patterns can also panic during registration. See [routing](routing.md).

### Why does my QUERY request return 400?

Check the Content-Type header. A request body and a method alone may not be sufficient. Read the [QUERY guide](query.md) for the rules.

### How do I investigate a generic 500?

Use an error observer to inspect the original error. Keep customer data and credentials out of reports. See [error handling](error-handling.md).

### Can I keep the request wrapper in a goroutine?

No. The framework reuses wrappers. Copy the data you need before returning. See [performance notes](performance.md).

### Which version should I install?

The quick start pins v0.1.0. Review the [changelog](../CHANGELOG.md) and [migration notes](migration.md) before upgrading. The API can change before v1.
