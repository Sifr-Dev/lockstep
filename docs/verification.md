# Verification

**English** | [العربية](ar/verification.md)

## Environment

The gates below ran with `go1.27.4` on `linux/amd64`. The module declares
`go 1.26.3`, so that version is the minimum supported toolchain.

## Gates

Formatting, vet and build produce no output on success.

```console
$ gofmt -l .
$ go vet ./...
$ go build ./...
```

Tests run in shuffle order, then again with the race detector:

```console
$ go test -shuffle=on -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	0.027s
ok  	github.com/Sifr-Dev/lockstep/api/tasks	0.006s
ok  	github.com/Sifr-Dev/lockstep/internal/cli	0.005s
ok  	github.com/Sifr-Dev/lockstep/internal/task	0.003s

$ go test -race -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	1.039s
ok  	github.com/Sifr-Dev/lockstep/api/tasks	1.022s
ok  	github.com/Sifr-Dev/lockstep/internal/cli	1.015s
ok  	github.com/Sifr-Dev/lockstep/internal/task	1.014s
```

Statement coverage:

```console
$ go test -cover -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	0.026s	coverage: 70.9% of statements
ok  	github.com/Sifr-Dev/lockstep/api/tasks	0.006s	coverage: 86.0% of statements
ok  	github.com/Sifr-Dev/lockstep/internal/cli	0.005s	coverage: 89.0% of statements
ok  	github.com/Sifr-Dev/lockstep/internal/task	0.004s	coverage: 94.2% of statements
```

The workflow gate that keeps CI wired to the default branch:

```console
$ python3 .github/scripts/check-push-branches.py origin
push trigger ['main'] covers default branch 'main'
```

The install path resolves from the public module:

```console
$ go install github.com/Sifr-Dev/lockstep@latest
go: downloading github.com/Sifr-Dev/lockstep v0.1.0
```

## Test counts

There are 33 top-level test functions, which expand to 45 runs including
subtests.

| Package | Top-level tests | Coverage |
|---|---|---|
| `github.com/Sifr-Dev/lockstep` | 9 | 70.9% |
| `github.com/Sifr-Dev/lockstep/api/tasks` | 11 | 86.0% |
| `github.com/Sifr-Dev/lockstep/internal/cli` | 5 | 89.0% |
| `github.com/Sifr-Dev/lockstep/internal/task` | 8 | 94.2% |

`internal/task` covers add, list, get, toggle, complete, delete, the title
bounds and concurrent adds under the `RWMutex`. `internal/cli` covers command
parsing, the error paths that keep a session open, context cancellation and
shared state with the HTTP handler. `api/tasks` covers the item route, the JSON
envelopes, every error code, the media type rule, the body limit and method
restrictions. The root package covers the CLI and API wiring, shared state
between the two surfaces, shutdown, the module metadata checks and the
documentation assertions.

Two tests exercise concurrency directly:

- `TestManagerSupportsConcurrentAdds` runs 100 goroutines against `Add` and
  asserts that every ID is unique.
- `TestHandlerCreatesTasksConcurrently` runs 50 concurrent HTTP creates and
  asserts unique IDs through the handler.

Both pass under `go test -race`.

## Documentation assertions

`documentation_test.go` reads `README.md` and `README.ar.md` and fails if either
file stops naming the route table, the error envelope, the in-memory scope, the
missing authentication, the same-origin default, the 64 KiB body limit or the
licence. It also fails if either file teaches the retired query-string form
`/api/tasks?id=`, and if the README stops referencing the banner asset.

## Live checks

The running server rejects the query-string form and returns the structured
error envelope for every failure:

```console
$ curl -si -X PATCH 'http://127.0.0.1:38417/api/tasks?id=1' | head -1
HTTP/1.1 405 Method Not Allowed

$ curl -s http://127.0.0.1:38417/api/tasks/nope
{"error":{"code":"invalid_id","message":"task ID must be a positive integer"}}

$ curl -s http://127.0.0.1:38417/nope
{"error":{"code":"route_not_found","message":"route not found"}}
```

The terminal and the API share one manager only in `--http` mode. In that mode a
task created with `POST /api/tasks` appears on the next terminal `list`:

```console
$ curl -s -X POST http://127.0.0.1:38418/api/tasks -H 'Content-Type: application/json' -d '{"title":"Created over HTTP"}'
{"task":{"id":1,"title":"Created over HTTP","status":"pending"}}
```

```console
list
1	pending	Created over HTTP
```
