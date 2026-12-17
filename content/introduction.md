---
title: Introduction
group: Getting started
url: /
prev: false
icon: book-open
weight: 10
description: "Learn how waitfor checks dependencies before starting a command or continuing a Go program."
---

**waitfor** is a Go library and command-line tool that waits for your dependencies to be ready before starting your app or running tests.

{{< flow >}}

## Quick example

Wait for an HTTP API, a PostgreSQL database and a config file. When all three are ready, start the local executable `./app`.

{{< tabs >}}
{{< tab name="CLI" icon="terminal" >}}
```sh
waitfor -r http://localhost:18080/health \
    -r postgres://localhost:5432/app \
    -r file://./config.json \
    ./app
```
{{< /tab >}}
{{< tab name="Go" icon="code" >}}
```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/go-waitfor/waitfor-fs/v2"
	waithttp "github.com/go-waitfor/waitfor-http/v2"
	"github.com/go-waitfor/waitfor-postgres/v2"
	"github.com/go-waitfor/waitfor/v2"
)

func main() {
	runner, err := waitfor.New(
		waithttp.Use(), postgres.Use(), fs.Use(),
	)
	if err != nil {
		log.Fatal(err)
	}
	app := waitfor.Program{
		Executable: "./app",
		Resources: []string{
			"http://localhost:18080/health",
			"postgres://localhost:5432/app",
			"file://./config.json",
		},
	}
	err = runner.RunTo(context.Background(), app, os.Stdout,
		waitfor.WithMaxElapsedTime(30*time.Second))
	if err != nil {
		log.Fatal(err)
	}
}
```
{{< /tab >}}
{{< /tabs >}}

[Install waitfor](/installation/) and [try the quick start](/quick-start/) with a temporary file. No database or running service is required.

## How it works

1. **Check each dependency.** The URL scheme selects a check. All checks start concurrently by default.
2. **Retry the ones that fail.** Each resource has its own retry schedule. Once a check succeeds, it stays complete for this wait.
3. **Run the command once.** If every check succeeds, waitfor starts the command. If a check runs out of attempts, the command never starts.

Once the command starts, waitfor stops checking. Your application handles any later outages.

## Supported resources

The [CLI](/command-line/) includes the following integrations. In Go, [register the ones you use](/go-library/).

{{% resource-table %}}

## Next steps

- [Run a command](/command-line/) after several services are ready.
- [Embed the Go library](/go-library/) to inspect individual results.
- [Check one path with a standalone tool](/standalone/) built from unreleased source. Your script controls what runs next.
- [Write a custom check](/custom-checks/) for an application-specific condition.
