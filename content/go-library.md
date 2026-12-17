---
title: Go library
group: Guides
icon: code
weight: 50
description: "Register Go integrations, wait with Test, and inspect per-resource results with Check."
---

Use the Go library when your program needs to decide what to do after a wait. A runner maps URL schemes to checks. Register the integrations you need with `waitfor.New` before the first wait.

## Create a module

From an empty directory with Go 1.26 or later, run the following commands.

```sh
go mod init example.com/readiness
go get github.com/go-waitfor/waitfor/v2@v2.0.0
go get github.com/go-waitfor/waitfor-fs/v2@v2.0.0
```

## Run a check

This complete program checks the same `app.ready` marker as the [CLI quick start](/quick-start/#wait-for-a-file). Save it as `main.go` in the new module.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/go-waitfor/waitfor-fs/v2"
	"github.com/go-waitfor/waitfor/v2"
)

func main() {
	runner, err := waitfor.New(fs.Use())
	if err != nil {
		log.Fatal(err)
	}
	err = runner.Test(context.Background(),
		[]string{"file://./app.ready"},
		waitfor.WithAttempts(20),
		waitfor.WithInterval(100*time.Millisecond),
		waitfor.WithMaxInterval(250*time.Millisecond),
		waitfor.WithMaxElapsedTime(10*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Ready")
}
```

Start the producer and run the program in the same shell.

```sh
(sleep 1 && touch app.ready) &
go run .
```

You should see `Ready`. The program will stop waiting if it runs out of attempts or reaches the shared ten-second deadline.

## Inspect individual results

Replace the `runner.Test` call and the rest of `main` after it with this snippet. It reports one result per target, in input order, even when a check fails.

```go
targets := []string{"file://./app.ready", "file://./missing.txt"}
results, err := runner.Check(context.Background(), targets,
	waitfor.WithAttempts(1),
	waitfor.WithMaxElapsedTime(10*time.Second))
for i, r := range results {
	fmt.Printf("check %d: attempts=%d ready=%t\n",
		i, r.Attempts, r.Err == nil)
}
if err != nil {
	log.Fatal(err)
}
```

The first result succeeds and the second fails. Using the index keeps any credentials in the resource URL out of the log.

## Add an HTTP check

Install the [HTTP integration](/integrations/http/) in the same module.

```sh
go get github.com/go-waitfor/waitfor-http/v2@v2.0.0
```

Import the module as `waithttp` and replace the constructor call with this snippet.

```go
runner, err := waitfor.New(fs.Use(), waithttp.Use())
```

Check the returned error as above. You can now include `http://localhost:18080/health` alongside the file URL. Register all schemes before calling a wait method. See [Go API](/go-api/) for command execution and error handling.
