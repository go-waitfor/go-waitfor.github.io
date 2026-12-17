---
title: Retries & timeouts
group: Guides
icon: clock
weight: 60
description: "Set per-resource attempt limits, tune backoff, and bound a wait with a deadline."
---

Each resource gets an immediate first check. If it fails with a retryable error, its own timer determines when to try again.

## Limit attempts

This example requires a local HTTP service and an executable named `./app`.

```sh
waitfor -r http://localhost:18080/health \
        --attempts 6 --interval 500ms --max-interval 3s \
        ./app
```

This allows one initial check and up to five retries. A successful resource stops retrying while its siblings continue. The CLI defaults to five total attempts per resource.

## Tune the delay

The initial interval defaults to 5 seconds. After each retry the base delay grows by a factor of 1.5. Jitter varies the delay by up to 50% to spread out retries. The maximum caps the actual delay, including jitter.

For example, with a 500 ms base and default jitter, the first delay can range from 250 to 750 ms. Probe time adds to the wait. A retry count alone cannot guarantee a completion time.

## Set a deadline in Go

For one shared 20-second budget, allow unlimited attempts and set a maximum elapsed time. This snippet assumes you have a [runner](/go-library/), a context, and a list of targets.

```go
err := runner.Test(ctx, targets,
	waitfor.WithAttempts(0),
	waitfor.WithInterval(250*time.Millisecond),
	waitfor.WithMaxInterval(3*time.Second),
	waitfor.WithMaxElapsedTime(20*time.Second),
)
```

The earlier of the caller’s deadline and the elapsed limit wins. The elapsed limit applies to readiness only. A program started by `Run` or `RunTo` uses the caller’s context.

## Bound concurrency

Use `waitfor.WithMaxConcurrency(4)` to limit a wait to four active resources. A resource keeps its slot during retry delays. Queued resources share the deadline and may finish with zero attempts.

## Stop retrying

From a custom probe, return `waitfor.Permanent(err)` when retrying cannot change the outcome. Cancellation is cooperative, so pass the context into blocking operations and return promptly.

The main CLI has no overall timeout flag. With `--attempts 0`, give the enclosing job a deadline. The unreleased [waitfor-fs command](/standalone/) has its own `--timeout` flag.
