# Test a Golpher route with httptest

The test passes an `httptest.NewRequest` and an `httptest.NewRecorder` directly to `app.ServeHTTP`, so it runs without opening a socket. It checks the status and decoded JSON for both requests.

| Request | Status | JSON body |
| --- | --- | --- |
| `GET /greet?name=Gopher` | 200 | `{"message":"Hello, Gopher"}` |
| `GET /greet` | 400 | `{"error":"name is required"}` |

Run from the repository root:

```sh
go test -count=1 ./examples/testing
```

Expected output (elapsed time varies):

```text
ok  	github.com/go-golpher/golpher/examples/testing	0.003s
```
