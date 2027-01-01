# Let in-flight requests finish

From the repository root, run `go run ./examples/graceful-shutdown`. In another terminal run `curl http://127.0.0.1:8080/work`. Press Ctrl+C in the **server terminal** when you see **work started**.

The server stops accepting connections. The first request still returns `work complete` after about three seconds. The process then exits. A second interrupt forces an immediate exit.

The signal cancels the first context. Shutdown gets a fresh context with a ten-second deadline so it has time to drain the request. The program waits for shutdown to finish before returning from main.

See [Deployment](../../docs/deployment.md) for server configuration.
