# Following a request through Golpher

Start with [App.ServeHTTP](../golpher.go). An application is a standard Go HTTP handler. The server owns connections and cancellation. Golpher owns route selection, handler execution and response helpers.

| Stage | Source | What to check when changing it |
| --- | --- | --- |
| Registration | [App](../golpher.go), [groups](../group.go) | Prefixes and middleware compose before serving. Registration freezes on the first request. |
| Dispatch | [Router](../router.go) | Static paths, named parameters, trailing wildcards and method matches must remain distinguishable. |
| Handler chain | [Middleware](../middleware.go) | A wrapper can stop the chain or call the next handler. Preserve the incoming request context when adapting standard middleware. |
| Input | [Request](../request.go) | Body reading is lazy. Test limits and malformed input at the point of consumption. |
| Output | [Response](../response.go), [errors](../error.go) | A response may already be committed when a handler returns an error. Check status, bytes and the observed error separately. |
| Reuse | [Performance notes](performance.md) | Request and response wrappers are pooled. Copy the values needed by long-running work before returning. |

## Where to put a test

Use [public API tests](../public_api_test.go) for behavior that a caller can observe. Use [internal tests](../golpher_test.go) for implementation invariants. For a change to route selection, test the public status code and body before measuring allocations. See [routing design](router-design.md) for details.
