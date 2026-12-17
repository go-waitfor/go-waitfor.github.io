---
title: Troubleshooting
group: Reference
icon: question-mark-circle
weight: 120
description: "Diagnose unknown schemes, missing files, stalled waits, and command failures."
---

Start with a single dependency and one attempt. If your API exposes a health endpoint on port 18080, use `echo` in a POSIX shell to tell whether the check succeeded. To test without an API, use the [local file example](/quick-start/).

```sh
waitfor -a 1 -r http://localhost:18080/health echo "Ready"
```

## Unknown scheme

Check the spelling against the [integration list](/integrations/). In Go, register the matching `Use()` configuration before the first wait. A factory or URL resolution failure can leave the attempt count at zero.

## File exists but the check fails

Run `pwd` in the same shell as waitfor. A relative path such as `file://./config.json` starts there. Use `file:///tmp/config.json` for an absolute path. When running in a container, check whether the file is visible inside that container.

## Service starts too early

A running process can still be initializing. Use a readiness endpoint that returns a failure status until the application is usable. Check redirects too. An HTTP request that lands on a successful login page can pass unexpectedly.

## Wait takes too long

An interval controls retry delays. It does not bound a slow probe. Check for `--attempts 0`, which allows unlimited retries. Use a job deadline for the CLI or [set an elapsed limit in Go](/retries/#set-a-deadline-in-go).

## Command never runs

Every check must pass. Test each URL with one attempt. If all succeed separately, check the executable path, the working directory, and the order of flags. Put waitfor flags before the executable.

## Unexpected exit code

The CLI returns `1` for its own readiness and configuration failures. A child can also return `1`. Substitute `echo "Ready"` for your command. If that runs, investigate the original command and its arguments.

For a reproducible issue, include the version, OS, sanitized command, and observed status in the [CLI tracker](https://github.com/go-waitfor/cli/issues) or [library tracker](https://github.com/go-waitfor/waitfor/issues).
