# Verification

## Gates

```console
$ gofmt -l .
$ go vet ./...
$ go test -shuffle=on -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	0.025s
ok  	github.com/Sifr-Dev/lockstep/api/tasks	0.005s
ok  	github.com/Sifr-Dev/lockstep/internal/cli	0.004s
ok  	github.com/Sifr-Dev/lockstep/internal/task	0.002s
$ go test -race -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	1.048s
ok  	github.com/Sifr-Dev/lockstep/api/tasks	1.022s
ok  	github.com/Sifr-Dev/lockstep/internal/cli	1.015s
ok  	github.com/Sifr-Dev/lockstep/internal/task	1.014s
$ go build ./...
$ python3 .github/scripts/check-push-branches.py origin
```

The branch check resolves the remote default branch and fails if the workflow's
`push` trigger stops naming it, which is how the workflow itself stays wired to
`main`.

## The 32 tests

- `internal/task` covers the manager: add, list, get, toggle, complete, delete,
  bounds on the title length and concurrent access around the `RWMutex`.
- `internal/cli` covers command parsing, the error paths that keep a session
  alive, and the terminal output.
- `api/tasks` covers the item route, the JSON envelope, every error code, the
  body limit, the media type rule and method restrictions.
- The root package covers the CLI and API wiring, shared-state visibility
  between the two surfaces, and the documentation assertions below.

## Documentation assertions

`documentation_test.go` reads this repository's README and fails if it stops
stating the contract: the `go run . --http` invocation, the canonical item route,
the note that the query-string `PATCH` is out of contract, the in-memory scope,
the missing authentication, the same-origin default, the 64 KiB body limit and
the licence. It also fails if the banner asset reference disappears.

## Live check

```console
$ go run . serve --addr 127.0.0.1:8080
HTTP API listening on http://127.0.0.1:8080

$ curl -si http://127.0.0.1:8080/api/tasks -H 'Content-Type: application/json' -d '{"title":"Write the integration test"}'
HTTP/1.1 201 Created
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Location: /api/tasks/1
Content-Length: 73

{"task":{"id":1,"title":"Write the integration test","status":"pending"}}

$ curl -si -X PATCH http://127.0.0.1:8080/api/tasks/1 | head -1
HTTP/1.1 200 OK
$ curl -s http://127.0.0.1:8080/api/tasks/1
{"task":{"id":1,"title":"Write the integration test","status":"done"}}

$ curl -si -X DELETE http://127.0.0.1:8080/api/tasks/1 | head -1
HTTP/1.1 204 No Content
$ curl -s http://127.0.0.1:8080/api/tasks/1
{"error":{"code":"task_not_found","message":"task not found"}}
```

The CLI session and the shared-manager mode:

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

`go run . --http --addr 127.0.0.1:8081` prints both the console banner and the
HTTP line, so the two surfaces are attached to the same manager in that mode.
