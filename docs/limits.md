# Limits

**English** | [العربية](ar/limits.md)

These are properties of the design, not missing configuration. Each one is
covered by the architecture or by a test.

## Storage and lifetime

- **In-memory only.** The task slice lives in the process heap. There is no
  database, file, write-ahead log, snapshot or recovery path.
- **All state is lost on exit.** A restart begins with no tasks and `nextID` at
  1, so IDs are not stable across restarts.
- **Single process.** State is not shared between processes. There is no file
  lock, shared memory, socket protocol or coordination service, so two
  `lockstep` processes never see each other's tasks. The name refers to lock-step
  consistency inside one process only.
- **One listener per process.** There is no clustering, replication or
  sharding.
- **No compaction.** Delete shortens the slice and later appends reuse its
  capacity, but the backing array is not shrunk and there is no compaction pass.
  There is no cap on the task count besides available memory.

## Cost per operation

- `Add` is O(1) amortised for the append plus O(len(title)) for validation,
  under a write lock.
- `List` is O(n) and allocates a new slice on every call.
- `Get`, `Toggle`, `Complete` and `Delete` are O(n) because they scan the slice.
- `Delete` shifts the tail, so it is O(n) in the worst case.
- There is no index by ID, status or title.

## Request limits

- Request body: 64 KiB, enforced on `Content-Length` and on streamed bodies.
- Title: 1 to 200 printable runes after trimming. Control and other
  non-printable runes are rejected.
- Header size: 1 MiB.
- Header read timeout: 5 seconds.
- Read and write timeouts: 15 seconds each.
- Idle timeout: 60 seconds.
- Graceful shutdown deadline: 5 seconds, after which open connections are
  closed.

## API surface

- No authentication, authorization, accounts, sessions or tenant separation.
- No CORS headers and no preflight support. `OPTIONS` returns 405.
- No TLS. The default listen address is `127.0.0.1:8080`, and TLS is expected to
  be terminated by a reverse proxy if the service is exposed.
- No rate limiting or request size limit beyond the body cap.
- No health, readiness, metrics or version endpoint.
- No conditional requests, no `ETag`, no `If-Match`, no idempotency keys.
- `PATCH` toggles the status and is not idempotent. There is no route that sets
  a status to a requested value.
- No bulk create, bulk delete or batch update.
- No filtering, search, sorting or pagination on the list route.
- Unknown paths return 404, including a trailing slash on a known path.
- `HEAD` returns 405, so clients cannot probe resources with a bodyless GET.

## Data model

A task has exactly three fields: `id`, `title`, `status`. There is no
description, priority, due date, tag, assignee, attachment, comment, timestamp
or ordering field. Creation order is the only order, and it is not exposed as a
timestamp.

## Interfaces

- The terminal has no `--json` mode, no non-interactive scripting mode and no
  command history.
- The terminal does not persist a history file.
- The terminal reads one line at a time with a 64 KiB line cap. A longer line is
  a scanner error and ends the session.
- The HTTP API has no client library in this repository and no OpenAPI
  document.

## Operational

- No structured logs beyond the standard library HTTP error log.
- No tracing, profiling endpoint or metrics.
- No graceful drain of the terminal session beyond stopping the loop.
- No supervision, systemd unit, container image or service definition in this
  repository.
