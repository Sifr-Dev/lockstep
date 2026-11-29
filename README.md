<div align="center">

<img src="assets/banner.svg" alt="lockstep — task manager and HTTP API" width="100%">

# lockstep

**A concurrency-safe, in-memory task manager with an interactive CLI and a JSON HTTP API.**

<p>
  <img alt="Go 1.26.3" src="https://img.shields.io/badge/GO-1.26.3-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=05070a">
  <img alt="Build: go build" src="https://img.shields.io/badge/BUILD-GO_BUILD-c8cdd7?style=for-the-badge&labelColor=05070a">
  <img alt="Tests: 32 passing" src="https://img.shields.io/badge/TESTS-32_PASSING-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/lockstep/actions/workflows/ci.yml/badge.svg">
</p>

</div>

> lockstep keeps tasks in one `RWMutex`-guarded manager and
> exposes that same manager through a terminal console and an HTTP contract.

<p align="center"><a href="README.ar.md">العربية</a> · <strong>English</strong></p>

## What it is

This is a deliberately small task service: tasks have a positive integer ID,
a bounded title and a `pending`/`done` status. The interactive CLI and the HTTP
API both operate on `internal/task.Manager`; when they run in one process they
share state, and when they do not, they do not. Nothing is persisted.

The module and binary are both named `lockstep`. The name suggests coordination;
the code does not coordinate across processes.

## Current capabilities

- **Manager operations** — `Add`, `List`, `Get`, `Toggle`, `Complete`, `Delete`,
  guarded by an `RWMutex`, returning values and copied slices rather than
  pointers into mutable state (`internal/task/manager.go`; `manager_test.go`).
- **Interactive CLI** — `add`, `list`, `done`, `delete`, `help`, `quit`; invalid
  input reports an error without ending the session (`internal/cli/cli.go`;
  `cli_test.go`).
- **HTTP API** — the canonical item route is `/api/tasks/{id}`:

  | Method | Path | Success |
  |---|---|---|
  | `GET` | `/api/tasks` | 200 |
  | `POST` | `/api/tasks` | 201 with `Location` |
  | `GET` | `/api/tasks/{id}` | 200 |
  | `PATCH` | `/api/tasks/{id}` | 200, toggles status |
  | `DELETE` | `/api/tasks/{id}` | 204 |

  The old query-string form `PATCH /api/tasks?id=N` is not part of this contract
  (`api/tasks/index.go`; `index_test.go`).
- **Stable error envelope** — `invalid_json`, `invalid_title`, `invalid_id`,
  `task_not_found`, `route_not_found`, `method_not_allowed`,
  `request_too_large`, `unsupported_media_type`, with the documented status
  codes (`api/tasks/index.go`; `index_test.go`).
- **Bounded input** — titles are trimmed and limited to 200 printable Unicode
  characters; request bodies are limited to 64 KiB; create requests must be
  `application/json` (`manager.go`, `index.go`).
- **One manager, two surfaces** — `go run . --http` starts both against the same
  instance; `serve` starts HTTP only (`main.go`; `main_test.go`).
- **Shared-state and concurrency tests** — concurrent creates, CLI/API wiring and
  cross-surface visibility (`main_test.go`, `internal/task/manager_test.go`).
- **32 Go tests**, run with `-shuffle=on` and again with `-race`.
- **Trigger guard in CI** — a job resolves the remote default branch and fails if
  the workflow's `push` trigger stops naming it
  (`.github/scripts/check-push-branches.py`).

## Quick start

```sh
git clone https://github.com/Sifr-Dev/lockstep.git
cd lockstep
go run .                                   # CLI only
go run . --http --addr 127.0.0.1:8080      # CLI + HTTP, shared manager
go run . serve --addr 127.0.0.1:8080       # HTTP only
```

```console
$ printf 'add Write the test\nlist\ndone 1\nlist\nquit\n' | go run .
added task 1
1	pending	Write the test
task 1 marked done
1	done	Write the test
```

```sh
curl -i http://127.0.0.1:8080/api/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Write the integration test"}'
```

## Verification

```sh
gofmt -l .
go vet ./...
go test -shuffle=on -count=1 ./...
go test -race -count=1 ./...
go build ./...
python3 .github/scripts/check-push-branches.py origin
```

Observed on this machine (2026-11-28; Go 1.27.4, AMD Ryzen 7 7435HS, Linux
7.3.4):

```text
ok  github.com/Sifr-Dev/lockstep                0.027s
ok  github.com/Sifr-Dev/lockstep/api/tasks      0.006s
ok  github.com/Sifr-Dev/lockstep/internal/cli   0.004s
ok  github.com/Sifr-Dev/lockstep/internal/task  0.003s
same four packages pass again under -race
```

Live HTTP check on this machine:

```text
POST   /api/tasks        -> 201, Location: /api/tasks/1
GET    /api/tasks        -> {"tasks":[{"id":1,...,"status":"pending"}]}
PATCH  /api/tasks/1      -> 200, status becomes "done"
DELETE /api/tasks/1      -> 204
GET    /api/tasks/1      -> 404 task_not_found
```

`documentation_test.go` asserts that the README keeps stating the contract
markers above, so the documentation cannot drift from the API silently.

## Architecture

```text
main.go                    CLI and optional HTTP runtime
internal/cli/              command parsing and terminal output
internal/task/             RWMutex-guarded manager and domain model
api/tasks/index.go         injectable HTTP handler and JSON contract
.github/scripts/           push-trigger branch check
documentation_test.go      README contract assertions
```

## State and security boundaries

- **In-memory only.** State is process-local and resets when the process
  restarts.
- **Sharing is process-scoped.** CLI and HTTP share state only when they use the
  same manager instance; `--http` provides that topology. Separate processes or
  serverless instances do not share memory.
- **No durable history.** No database, file store, write-ahead log or recovery
  path.
- **No authentication or authorization.** Intended for a local or trusted
  single-user environment, not a multi-user public service.
- **Same-origin by default.** No wildcard or permissive CORS headers are emitted
  and preflight requests are not granted.
- **Deployment is not claimed.** The exported `Handler` can be adapted, but no
  hosted route mapping has been verified for this repository.

## Limitations

- Everything is lost on restart; there is no persistence or export.
- No users, sessions, permissions, or audit trail.
- `PATCH` toggles rather than sets a requested status; the CLI `done` is
  idempotent while the API toggle is not.
- IDs are assigned incrementally per process and are not stable across restarts.
- Titles are capped at 200 printable Unicode characters and bodies at 64 KiB;
  there is no pagination or filtering on `GET /api/tasks`.
- No TLS; the default bind address is loopback and the service should not be
  exposed without a reverse proxy.
- No benchmark is claimed: the workload is an in-memory slice behind a mutex.

## Roadmap (NOT IMPLEMENTED)

- Optional persistent store with an explicit migration path.
- Authentication and per-user task lists.
- `PUT` to set a status, and filtering/pagination on the list route.
- A `--json` CLI output mode.
- A container image and a systemd unit.
- Cross-process coordination (the name suggests it; the code does not do it).

## License

MIT. See [LICENSE](LICENSE).

---

<p align="center">
  <img src="assets/negative-mark.svg" alt="Negative mark" width="40" height="40"><br>
  Part of the <strong>Negative</strong> portfolio · <a href="README.ar.md">العربية</a>
</p>
