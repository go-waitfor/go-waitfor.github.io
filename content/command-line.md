---
title: Command line
group: Guides
prev: /quick-start
icon: terminal
weight: 40
description: "Use resource URLs and flags to start a child process once all checks pass."
---

Place the waitfor options first, then the command and its arguments. Each `-r` adds one dependency.

## Check one resource

Start a test process when a local API responds. This example needs a project with an `npm test` script and an API listening on port 18080.

```sh
waitfor -r http://localhost:18080/health npm test
```

The HTTP check sends a GET request. Choose an endpoint that returns a successful status only when the service can handle the work your tests need.

## Check multiple resources

Repeat `-r` to wait for a file and an endpoint together. This example needs a Go module, a local `config.json` and an API on port 18080.

```sh
waitfor -r file://./config.json \
        -r http://localhost:18080/health \
        --attempts 10 --interval 500ms --max-interval 4s \
        go test -count=1 ./...
```

Each resource gets up to ten attempts. The `-count=1` flag goes to `go test`. The command starts once, after both checks succeed.

## Use environment variables

For a CI job with the same prerequisites, set the options in the environment. Separate resource URLs with commas. A command-line flag overrides the corresponding environment variable.

```sh
export WAITFOR_RESOURCE="file://./config.json,http://localhost:18080/health"
export WAITFOR_ATTEMPTS=10
export WAITFOR_INTERVAL=500ms
export WAITFOR_MAX_INTERVAL=4s
waitfor go test -count=1 ./...
```

## Handle the exit status

A configuration or readiness failure returns `1` before the command starts. Once the command runs, waitfor streams its output and preserves its exit status. A failing test suite can therefore fail a CI job directly. [Try both outcomes locally](/quick-start/#try-a-failed-check).

See [CLI reference](/cli-reference/) for every option and [Integrations](/integrations/) for URL formats.
