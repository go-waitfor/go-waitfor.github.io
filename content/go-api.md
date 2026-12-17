---
title: Go API
group: Reference
icon: document-text
weight: 110
description: "Compare Runner methods, retry options, result fields, and errors in waitfor v2."
---

Import `github.com/go-waitfor/waitfor/v2`. For full signatures, see [the v2.0.0 package documentation](https://pkg.go.dev/github.com/go-waitfor/waitfor/v2@v2.0.0) and the [core repository](https://github.com/go-waitfor/waitfor).

## Runner methods

Create a runner with `waitfor.New(configs...)` and check the returned error before use.

| Method | Return value | Use when |
| --- | --- | --- |
| `Test` | `error` | Only overall readiness matters. |
| `Check` | `[]Result, error` | You need details for each dependency. |
| `Run` | Combined output and an error | The command has bounded output. |
| `RunTo` | `error` | You want to stream output to an `io.Writer`. |

The first valid wait freezes the resource registry. A valid empty resource list succeeds immediately.

## Options

| Option | Default | Effect |
| --- | --- | --- |
| `WithAttempts` | `5` | Total calls per resource, including the first |
| `WithInterval` | `5s` | Initial retry delay before jitter |
| `WithMaxInterval` | `60s` | Cap on each actual delay |
| `WithMaxElapsedTime` | `0` | Shared readiness deadline, disabled by default |
| `WithMaxConcurrency` | `0` | Active resources per wait, unlimited by default |
| `WithMultiplier` | `1.5` | Growth factor for the base delay |
| `WithRandomizationFactor` | `0.5` | Jitter factor between zero and one |
| `WithAttemptObserver` | `nil` | Callback when a retry is planned |

See [Retries & timeouts](/retries/) for examples. An observer runs synchronously, so keep it brief.

## Results and errors

`Check` returns results in input order, including duplicates. A `Result` contains `Resource`, `Attempts`, `Duration`, and `Err`. The raw URL and probe error can contain sensitive data.

Use `errors.Is` to check the following errors. Use `errors.As` with `*waitfor.WaitError` for a list of failed resources.

| Error | Meaning |
| --- | --- |
| `waitfor.ErrInvalidOption` | Option validation failed before any check. |
| `waitfor.ErrResourceNotFound` | The scheme has no registered factory. |
| `waitfor.ErrRegistryFrozen` | Registration happened after the first valid wait. |
| `waitfor.ErrWait` | At least one resource failed. |
| `context.DeadlineExceeded` | The wait or caller deadline expired. |
| `context.Canceled` | The calling context was canceled. |

## Run a command

This snippet assumes a runner with the HTTP integration, an existing `err` variable, and the `context`, `os`, and `time` imports.

```go
program := waitfor.Program{
	Executable: "go",
	Args:       []string{"test", "./..."},
	Resources:  []string{"http://localhost:18080/health"},
}
err = runner.RunTo(context.Background(), program, os.Stdout,
	waitfor.WithMaxElapsedTime(30*time.Second))
```

The 30-second budget covers readiness. To also limit the child process, supply a context with its own deadline.
