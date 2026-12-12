<div align="center">

<p align="center"><img src="assets/brand/product.svg" alt="lockstep" width="64" height="64"></p>

# lockstep

```text
█      ███   ████ █   █  ████ █████ █████ ████
█     █   █ █     █  █  █       █   █     █   █
█     █   █ █     ███    ███    █   ████  ████
█     █   █ █     █  █      █   █   █     █
█████  ███   ████ █   █ ████    █   █████ █
```

**A concurrency-safe, in-memory task manager with an interactive CLI and a JSON HTTP API.**

<p>
  <img alt="Go 1.26.3" src="https://img.shields.io/badge/GO-1.26.3-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=05070a">
  <img alt="Build: go build" src="https://img.shields.io/badge/BUILD-GO_BUILD-c8cdd7?style=for-the-badge&labelColor=05070a">
  <img alt="Tests: 33 passing" src="https://img.shields.io/badge/TESTS-33_PASSING-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/lockstep/actions/workflows/ci.yml/badge.svg">
</p>

</div>

lockstep keeps one task list inside one process and exposes it through two
surfaces: an interactive terminal console and a JSON HTTP API. It is for a
developer who wants a scratch task list in the shell and a small HTTP endpoint
in the same binary, without running a database.

Both surfaces operate on the same `task.Manager`. In `--http` mode the terminal
and the API read and write the same slice, so a task created over HTTP is
visible to the next `list` command and the other way round. Every mutation is
guarded by one `sync.RWMutex`, which makes the manager safe for concurrent HTTP
requests and terminal commands inside one process.

State is in memory only. When the process exits, every task is gone.

<p align="center"><a href="README.ar.md">العربية</a> · <strong>English</strong></p>

## Install

Requires Go 1.26.3 or newer.

```sh
go install github.com/Sifr-Dev/lockstep@latest
```

`go install` writes the binary to `$(go env GOBIN)`, which defaults to
`$(go env GOPATH)/bin`. Add that directory to `PATH` if it is not there already.

The module path and the binary are both `lockstep`.

## Quick start

Start the HTTP server:

```console
$ lockstep serve --addr 127.0.0.1:38417
HTTP API listening on http://127.0.0.1:38417
```

Create a task and read the list from a second terminal:

```console
$ curl -si http://127.0.0.1:38417/api/tasks -H 'Content-Type: application/json' -d '{"title":"Write the integration test"}'
HTTP/1.1 201 Created
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Location: /api/tasks/1
Date: Wed, 02 Dec 2026 04:53:29 GMT
Content-Length: 73

{"task":{"id":1,"title":"Write the integration test","status":"pending"}}

$ curl -s http://127.0.0.1:38417/api/tasks
{"tasks":[{"id":1,"title":"Write the integration test","status":"pending"}]}

$ curl -s http://127.0.0.1:38417/api/tasks/1
{"task":{"id":1,"title":"Write the integration test","status":"pending"}}
```

Use the interactive CLI from a third terminal. This is a separate process, so it
has its own empty manager:

```console
$ printf 'add Write the test\nlist\ndone 1\nlist\nquit\n' | lockstep
SIFR task manager // in-memory session
Commands:
  add <title>  create a pending task
  list          list tasks and status
  done <id>     mark a task as done
  delete <id>   remove a task
  help          show this help
  quit          leave the CLI
added task 1
1	pending	Write the test
task 1 marked done
1	done	Write the test
```

A bad command prints an error and the session continues:

```console
$ printf 'add\nbogus\nquit\n' | lockstep
SIFR task manager // in-memory session
Commands:
  add <title>  create a pending task
  list          list tasks and status
  done <id>     mark a task as done
  delete <id>   remove a task
  help          show this help
  quit          leave the CLI
error: title must contain between 1 and 200 printable characters
error: unknown command "bogus"
```

### One process, both surfaces

`--http` runs the terminal and the API on the same manager. Start it:

```console
$ lockstep --http --addr 127.0.0.1:38418
HTTP API listening on http://127.0.0.1:38418
SIFR task manager // in-memory session
Commands:
  add <title>  create a pending task
  list          list tasks and status
  done <id>     mark a task as done
  delete <id>   remove a task
  help          show this help
  quit          leave the CLI
```

Create a task over HTTP from another terminal:

```console
$ curl -s -X POST http://127.0.0.1:38418/api/tasks -H 'Content-Type: application/json' -d '{"title":"Created over HTTP"}'
{"task":{"id":1,"title":"Created over HTTP","status":"pending"}}

$ curl -s http://127.0.0.1:38418/api/tasks
{"tasks":[{"id":1,"title":"Created over HTTP","status":"pending"}]}
```

Back in the first terminal, the CLI sees the same task:

```console
list
1	pending	Created over HTTP
quit
```

## Terminal commands

| Command | Effect |
|---|---|
| `add <title>` | Create a pending task and print its ID. |
| `list` | Print `id`, status and title for every task, one per line. |
| `done <id>` | Mark a task as done. Repeating it leaves the task done. |
| `delete <id>` | Remove a task. |
| `help` | Print the command list. |
| `quit`, `exit` | Leave the CLI. End of input also exits. |

Commands are case-insensitive. The first word selects the command and the rest
of the line is the title for `add`, so a title may contain spaces. IDs are
positive integers.

## HTTP API

The API has two resource paths and returns JSON for every response except
`204 No Content`.

A task is:

```json
{"id":1,"title":"Write the integration test","status":"pending"}
```

`id` is a positive integer assigned at creation. `title` is a string between 1
and 200 printable runes. `status` is `pending` or `done`.

### Routes

| Method | Path | Success | Body |
|---|---|---|---|
| `GET` | `/api/tasks` | 200 | `{"tasks":[task, ...]}` |
| `POST` | `/api/tasks` | 201 with `Location: /api/tasks/{id}` | `{"task":task}` |
| `GET` | `/api/tasks/{id}` | 200 | `{"task":task}` |
| `PATCH` | `/api/tasks/{id}` | 200 | `{"task":task}`, status toggled |
| `DELETE` | `/api/tasks/{id}` | 204 | empty |

An empty list is `{"tasks":[]}`. `PATCH` takes no request body. `DELETE` returns
no body. Repeating `PATCH` flips the status back, so it is not idempotent. There
is no route that sets a status directly.

A method outside the table returns `405 Method Not Allowed` with an `Allow`
header naming the methods that the path accepts. A path outside the table,
including a trailing slash such as `/api/tasks/`, returns `404 Not Found` with
the `route_not_found` error code. `HEAD` and `OPTIONS` return `405`, because only
the methods in the table are registered.

### Errors

Every error uses the same envelope:

```json
{"error":{"code":"task_not_found","message":"task not found"}}
```

| Status | Code | Cause |
|---|---|---|
| 400 | `invalid_title` | The title is empty, blank, contains a non-printable rune, or exceeds 200 runes. |
| 400 | `invalid_json` | The body is not one JSON object, has an unknown field, or is malformed. |
| 400 | `invalid_id` | The path ID is not a positive integer. |
| 404 | `task_not_found` | No task has the requested ID. |
| 404 | `route_not_found` | The path is not part of the API. |
| 405 | `method_not_allowed` | The method is not allowed on the path. |
| 413 | `request_too_large` | The body exceeds 64 KiB. |
| 415 | `unsupported_media_type` | A create request has a media type other than `application/json`. |
| 500 | `internal_error` | A manager call or response encoding failed. |

Real responses from the running server:

```console
$ curl -si http://127.0.0.1:38417/api/tasks -d '{"title":"x"}' | head -1
HTTP/1.1 415 Unsupported Media Type
$ curl -si -X PUT http://127.0.0.1:38417/api/tasks | head -1
HTTP/1.1 405 Method Not Allowed
$ curl -s -X POST http://127.0.0.1:38417/api/tasks -H 'Content-Type: application/json' -d '{bad'
{"error":{"code":"invalid_json","message":"request body must be a JSON object with a title field"}}
$ curl -s http://127.0.0.1:38417/nope
{"error":{"code":"route_not_found","message":"route not found"}}
$ curl -s http://127.0.0.1:38417/api/tasks/nope
{"error":{"code":"invalid_id","message":"task ID must be a positive integer"}}
```

### Request rules

- A create request must use `application/json`. Parameters such as
  `; charset=utf-8` are accepted, any other media type is not.
- A request body is at most 64 KiB. A larger body returns 413, whether the size
  arrives in `Content-Length` or in a stream.
- The create body is exactly one JSON object with one field, `title`. Unknown
  fields and a second JSON value are rejected with 400.
- A title is trimmed before validation. It must contain between 1 and 200
  printable runes after trimming.
- `PATCH` and `DELETE` do not read a body.

### Response headers

JSON responses carry `Content-Type: application/json; charset=utf-8` and
`Cache-Control: no-store`. `POST` also sets `Location`. `DELETE` returns 204
with no body.

## What is not implemented

- No persistence. There is no database, file store, write-ahead log, snapshot or
  recovery path, so all tasks are lost on exit.
- No multi-user support. There are no accounts, sessions, permissions or
  per-user lists, and no authentication on the API.
- No cross-process coordination. Two processes have two independent managers,
  and the name does not imply otherwise.
- No `PUT` or `PATCH` body that sets a status. The only status mutation over
  HTTP is the toggle.
- No filtering, search, sorting or pagination on `GET /api/tasks`.
- No task fields beyond `id`, `title` and `status`: no description, priority,
  due date, tags, assignee or notes.
- No TLS, no CORS headers, no rate limiting, no health endpoint and no metrics.
- No `--json` output mode for the terminal.
- No bulk routes, conditional requests (`ETag`, `If-Match`) or idempotency keys.

The full list of operational limits is in [docs/limits.md](docs/limits.md).

## State and security boundaries

- **In-memory only.** State is process-local and resets when the process
  restarts.
- **Sharing is process-scoped.** The terminal and the API share state only when
  `--http` gives them the same manager instance. Separate processes do not share
  memory.
- **No authentication or authorization.** Run it on a local or trusted
  single-user machine, not as a public service.
- **Same-origin by default.** No wildcard or permissive CORS headers are sent,
  and preflight requests are not granted.
- **No durable history.** There is no audit trail, and deleting a task is
  immediate.

## Documentation

- [docs/architecture.md](docs/architecture.md): process wiring, the locking
  model, storage and the two interface layers.
- [docs/verification.md](docs/verification.md): the gates, test counts and the
  race detector result.
- [docs/limits.md](docs/limits.md): what the design does not cover.
- [docs/ar/architecture.md](docs/ar/architecture.md): the same three documents
  in Arabic.

## Testing

```sh
gofmt -l .
go vet ./...
go test -shuffle=on -count=1 ./...
go test -race -count=1 ./...
go build ./...
```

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

33 top-level Go tests, 45 with subtests, passing in shuffle order and again under
the race detector. The suite includes 50 concurrent HTTP creates and a shared
manager between the terminal and the API. `documentation_test.go` keeps this
README and `README.ar.md` tied to the route table and the error shape, so the
documentation cannot drift from the API silently.

<p align="center"><picture><source media="(prefers-color-scheme: light)" srcset="assets/brand/lockup-horizontal-light.svg"><img src="assets/brand/lockup-horizontal-dark.svg" alt="Sifr" width="240"></picture><br><sub><a href="https://sifr.is-a.dev/p/lockstep/">lockstep</a> · part of <a href="https://sifr.is-a.dev">Sifr</a> · <a href="assets/brand/README.md">Brand assets</a></sub></p>

## License

MIT, see [LICENSE](LICENSE). Copyright (c) 2026 Mohamed Salahy.
