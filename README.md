<div align="center">

<img src="assets/banner.svg" alt="lockstep — task manager and HTTP API" width="100%">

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
  <img alt="Tests: 32 passing" src="https://img.shields.io/badge/TESTS-32_PASSING-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/lockstep/actions/workflows/ci.yml/badge.svg">
</p>

</div>

A small task list you can use from a terminal or over HTTP. Both use the same
in-memory list, so tasks you add in one show up in the other when they run in
the same process. Nothing is saved, and everything is lost on restart.

<p align="center"><a href="README.ar.md">العربية</a> · <strong>English</strong></p>

The name suggests it coordinates across processes. It does not: one manager
instance inside one process is the whole story.

## Install

```sh
git clone https://github.com/Sifr-Dev/lockstep.git
cd lockstep
go build ./...
go run .
```

The module and the binary are both named `lockstep`.

## Run it

```sh
go run .                                   # terminal only
go run . --http --addr 127.0.0.1:8080      # terminal and HTTP, same list
go run . serve --addr 127.0.0.1:8080       # HTTP only
```

```console
$ printf 'add Write the test\nlist\ndone 1\nlist\nquit\n' | go run .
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
$ printf 'add\nbogus\nquit\n' | go run .
error: title must contain between 1 and 200 printable characters
error: unknown command "bogus"
```

## Terminal commands

`add <title>`, `list`, `done <id>`, `delete <id>`, `help`, `quit`.

## HTTP API

The canonical item route is `/api/tasks/{id}`:

| Method | Path | Success |
|---|---|---|
| `GET` | `/api/tasks` | 200 |
| `POST` | `/api/tasks` | 201 with `Location` |
| `GET` | `/api/tasks/{id}` | 200 |
| `PATCH` | `/api/tasks/{id}` | 200, toggles pending and done |
| `DELETE` | `/api/tasks/{id}` | 204 |

The old query-string form `PATCH /api/tasks?id=N` is not part of this contract.

```console
$ curl -si http://127.0.0.1:8080/api/tasks -H 'Content-Type: application/json' -d '{"title":"Write the integration test"}'
HTTP/1.1 201 Created
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Location: /api/tasks/1
Content-Length: 73

{"task":{"id":1,"title":"Write the integration test","status":"pending"}}

$ curl -s http://127.0.0.1:8080/api/tasks
{"tasks":[{"id":1,"title":"Write the integration test","status":"pending"}]}

$ curl -si -X PATCH http://127.0.0.1:8080/api/tasks/1 | head -1
HTTP/1.1 200 OK
$ curl -s http://127.0.0.1:8080/api/tasks/1
{"task":{"id":1,"title":"Write the integration test","status":"done"}}

$ curl -si -X DELETE http://127.0.0.1:8080/api/tasks/1 | head -1
HTTP/1.1 204 No Content
$ curl -s http://127.0.0.1:8080/api/tasks/1
{"error":{"code":"task_not_found","message":"task not found"}}
```

Errors come back as JSON with one of these codes: `invalid_json`,
`invalid_title`, `invalid_id`, `task_not_found`, `route_not_found`,
`method_not_allowed`, `request_too_large`, `unsupported_media_type`.

```console
$ curl -si http://127.0.0.1:8080/api/tasks -d '{"title":"x"}' | head -1
HTTP/1.1 415 Unsupported Media Type
$ curl -si -X PUT http://127.0.0.1:8080/api/tasks | head -1
HTTP/1.1 405 Method Not Allowed
$ curl -s -X POST http://127.0.0.1:8080/api/tasks -H 'Content-Type: application/json' -d '{bad'
{"error":{"code":"invalid_json","message":"request body must be a JSON object with a title field"}}
$ curl -s http://127.0.0.1:8080/nope
{"error":{"code":"route_not_found","message":"route not found"}}
```

Rules: a title is trimmed and at most 200 printable characters. A request body
is at most 64 KiB. A create request must use `application/json`.

## State and security boundaries

- **In-memory only.** State is process-local and resets when the process
  restarts.
- **Sharing is process-scoped.** The CLI and the API share state only when they
  use the same manager instance, which `--http` provides. Separate processes do
  not share memory.
- **No authentication or authorization.** Use it on a local or trusted
  single-user machine, not as a public service.
- **Same-origin by default.** No wildcard or permissive CORS headers are sent,
  and preflight requests are not granted.
- **No durable history.** No database, file store, write-ahead log or recovery
  path.

## Limits

- Nothing is saved or exported.
- No users, permissions or history.
- `PATCH` toggles the status, it does not set it. The terminal `done` is
  idempotent, the API toggle is not.
- IDs count up from 1 on each start.
- No paging or filtering on the list.
- No TLS. It listens on loopback by default, so put a reverse proxy in front
  before exposing it.

## What it does not do

- No persistent store and no migration path.
- No login and no per-user lists.
- No `PUT` to set a status, and no filtering or paging on the list route.
- No `--json` output for the terminal.
- No container image and no systemd unit.
- No cross-process coordination, despite the name.

## Testing

```sh
gofmt -l .
go vet ./...
go test -shuffle=on -count=1 ./...
go test -race -count=1 ./...
go build ./...
python3 .github/scripts/check-push-branches.py origin
```

```console
$ go test -shuffle=on -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	0.025s
ok  	github.com/Sifr-Dev/lockstep/api/tasks	0.005s
ok  	github.com/Sifr-Dev/lockstep/internal/cli	0.004s
ok  	github.com/Sifr-Dev/lockstep/internal/task	0.002s
```

32 Go tests, run shuffled and again with the race detector, including concurrent
creates and state shared between the terminal and the API. `documentation_test.go`
also checks that this README keeps stating the contract above, so the
documentation cannot drift from the API silently. The record is in
[docs/verification.md](docs/verification.md).

## License

MIT, see [LICENSE](LICENSE).

---

<p align="center">
  <img src="assets/negative-mark.svg" alt="Negative mark" width="40" height="40"><br>
  <a href="README.ar.md">العربية</a>
</p>
