---
title: Custom checks
group: Guides
next: /integrations
icon: puzzle
weight: 70
description: "Implement a context-aware Go readiness probe using ResourceConfig and ResourceFunc."
---

Create a custom check when the application needs a condition that a built-in integration cannot express. This example waits for an environment variable to contain a value.

## Define a resource

In a [Go module with waitfor v2](/installation/#go-library), save this program as `main.go`. The factory resolves the URL once. The function it returns runs on each attempt.

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/go-waitfor/waitfor/v2"
)

func variable(u *url.URL) (waitfor.Resource, error) {
	name := u.Host
	if name == "" || u.Path != "" {
		return nil, errors.New("expected env://NAME")
	}
	return waitfor.ResourceFunc(func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if os.Getenv(name) == "" {
			return errors.New("variable is empty")
		}
		return nil
	}), nil
}

func main() {
	runner, err := waitfor.New(waitfor.ResourceConfig{
		Scheme:  []string{"env"},
		Factory: variable,
	})
	if err != nil {
		log.Fatal(err)
	}
	err = runner.Test(context.Background(),
		[]string{"env://APP_MODE"}, waitfor.WithAttempts(1))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Mode configured")
}
```

## Run the example

```sh
APP_MODE=test go run .
```

The program prints `Mode configured`. Try `APP_MODE= go run .` to see the failure. One attempt is enough here because a change in a parent shell cannot update a running child’s environment.

## Handle failures

- Return an error from the factory for invalid configuration. The runner records zero attempts.
- Return `nil` from the check when ready, or an error to let the runner retry.
- Wrap an unrecoverable check error with `waitfor.Permanent`. Honor the supplied context in any network or filesystem work.

## Register a scheme

Each scheme must be unique. Register checks before the first valid wait freezes the runner’s registry. Your Go application owns the new scheme. The distributed CLI still recognizes only its [compiled-in integrations](/integrations/).

To share a reusable probe, see the [contrib guide](https://github.com/go-waitfor/contrib/blob/main/CONTRIBUTING.md).
