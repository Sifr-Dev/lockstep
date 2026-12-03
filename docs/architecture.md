# Architecture

**English** | [العربية](ar/architecture.md)

lockstep is one process with two interfaces over a single state object. The
binary has no external dependencies, no database and no background workers.

## Packages

| Path | Package | Role |
|---|---|---|
| `main.go` | `main` | Flags, the `serve` subcommand, process wiring and shutdown. |
| `internal/task` | `task` | The `Manager`, task values and validation. |
| `internal/cli` | `cli` | The interactive terminal console. |
| `api/tasks` | `handler` | The JSON HTTP handler. |
| `documentation_test.go` | `main` | Contract assertions over the README files. |

`internal/task` owns all state. The HTTP and terminal layers never keep task
data of their own.

## Process wiring

`run` in `main.go` has three modes:

- `lockstep` creates one `task.Manager` and hands it to `cli.New`.
- `lockstep serve` creates one `task.Manager` and hands it to
  `handler.NewHandler`, with no terminal loop.
- `lockstep --http` creates one `task.Manager`, starts the HTTP server on the
  requested address, and hands the same pointer to both `handler.NewHandler` and
  `cli.New`. This is the only mode where the two surfaces share state.

The manager pointer is the unit of sharing. Two processes, or two managers in
one process, are two independent lists.

## Locking model

`task.Manager` holds one `sync.RWMutex` beside a `[]Task` and a `nextID` counter:

```go
type Manager struct {
	mu     sync.RWMutex
	tasks  []Task
	nextID int
}
```

The model is a single lock over the whole collection, not a lock per task.

| Method | Lock | Work |
|---|---|---|
| `Add` | write | Assign the next ID, append a pending task. |
| `List` | read | Copy the slice and return the copy. |
| `Get` | read | Linear scan for the ID. |
| `Toggle` | write | Flip `pending` and `done`, return the updated value. |
| `Complete` | write | Set `done`, return the updated value. |
| `Delete` | write | Remove the element and shift the tail. |

`Add` trims and validates the title before it takes the write lock, because
validation reads no shared state. ID allocation happens inside the write lock,
so two concurrent creates cannot receive the same ID.

`List` copies into a new slice while holding the read lock. `Task` contains an
`int`, a `string` and a defined string type, so the copy shares no mutable state
with the manager. A caller that edits the returned slice or a returned `Task`
cannot change stored state. `Get`, `Toggle` and `Complete` return `Task` values,
not pointers, for the same reason.

`Toggle` and `Complete` differ on purpose. `Toggle` flips the current status, so
two toggles restore the original state. `Complete` sets `done` and is idempotent,
which is why the terminal `done` command is safe to repeat.

No method holds the lock while doing I/O. The JSON encoder runs after the manager
call returns, outside the critical section.

## Storage

Tasks live in a slice in creation order. IDs increase from 1 and are never
reused. There is no map index and no secondary ordering:

- Lookup, toggle, complete and delete scan the slice, so each is O(n).
- Delete rebuilds the slice in place with `append(tasks[:i], tasks[i+1:]...)`
  and keeps the relative order of the remaining tasks.
- Removing a task shortens the slice but does not shrink its capacity, so the
  backing array keeps its allocation until the manager is discarded. There is no
  compaction pass and no cap on the number of tasks besides available memory.

Nothing is serialised. There is no file, write-ahead log, snapshot or recovery
path, and a restart begins with an empty slice and `nextID` at 1.

## HTTP layer

`handler.NewHandler` builds a `http.ServeMux` with three patterns:

- `/api/tasks` for the collection.
- `/api/tasks/{id}` for one task, using the Go 1.22 wildcard syntax.
- `/` as a catch-all that returns the structured `route_not_found` error.

Method dispatch is manual inside each handler, which is what produces the
`Allow` header on a 405. The handler never uses middleware, so no CORS headers,
authentication, rate limiting or request IDs are added.

A create request passes through these steps:

1. `mime.ParseMediaType` requires `application/json`.
2. `ContentLength` above 64 KiB is rejected before the body is read.
3. `http.MaxBytesReader` caps a streamed body at 64 KiB.
4. `json.Decoder` with `DisallowUnknownFields` reads one object.
5. A second decode must return `io.EOF`, which rejects a second JSON value.
6. `manager.Add` validates the title and appends the task.

Errors are written by one helper as
`{"error":{"code":"...","message":"..."}}`. Success bodies use one of two
envelopes: `{"tasks":[...]}` or `{"task":{...}}`. Every JSON response sets
`Content-Type: application/json; charset=utf-8` and `Cache-Control: no-store`.
`POST` adds `Location`, and `DELETE` writes 204 with no body.

The `http.Server` in `main.go` sets `ReadHeaderTimeout` to 5 seconds,
`ReadTimeout` and `WriteTimeout` to 15 seconds, `IdleTimeout` to 60 seconds and
`MaxHeaderBytes` to 1 MiB. The error logger writes to the process error stream.

The `api/tasks` package also exports `Handler`, a function that serves a
package-level manager. It exists for function-style deployment and tests. The
binary always calls `NewHandler` with its own manager.

## CLI layer

`cli.New` takes the manager, an input reader and an output writer. `RunContext`
prints the banner and command list, then scans input line by line.

A goroutine reads standard input through `bufio.Scanner` with a 1 KiB initial
buffer and a 64 KiB line cap. It forwards lines over an unbuffered channel. The
main loop selects between the line channel and a context, so a signal can end
the session even while the reader is blocked.

`Execute` splits the line at the first space or tab, lowercases the command word
and dispatches:

- `add` passes the rest of the line to `manager.Add`.
- `done` and `delete` parse a positive integer ID and call `Complete` or
  `Delete`.
- `help` reprints the command list.
- `quit` and `exit` return the sentinel `ErrExit`.
- An empty line does nothing.

Command errors are printed as `error: ...` and the loop continues. `quit`,
end of input and context cancellation end the loop.

## Concurrency and shutdown

`main` derives a context from `signal.NotifyContext` for `SIGINT` and `SIGTERM`.

In `serve` mode, `serveAPI` selects between the context and the server's error
channel. On cancellation it calls `http.Server.Shutdown` with a 5 second
deadline and falls back to `Close` if the deadline expires.

In `--http` mode the terminal loop runs on the main goroutine. When it returns,
the server is shut down with the same 5 second deadline. In-flight requests are
allowed to finish until then.
