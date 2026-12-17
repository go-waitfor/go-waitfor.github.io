---
title: CLI reference
group: Reference
prev: /standalone
icon: adjustments
weight: 100
description: "Look up waitfor flags, environment variables, duration formats, and exit codes."
---

The general-purpose CLI checks one or more resources before launching a command. The standalone commands have [separate options](/standalone/#options).

## Usage

```text
waitfor [options] -r URL [-r URL ...] command [arguments...]
```

Put all waitfor flags before the command. Everything following its name goes to the child process.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `-r`, `--resource` | Required | A [resource URL](/integrations/). Repeat for more than one. |
| `-a`, `--attempts` | `5` | Total attempts per resource. Zero means unlimited. |
| `--interval` | `5s` | Initial retry interval. |
| `--max-interval` | `60s` | Maximum actual delay, including jitter. |
| `-h`, `--help` | | Show usage and defaults. |
| `-v`, `--version` | | Show the version in versioned builds. |

Intervals accept whole seconds or Go durations. For example, `3` and `3s` are equivalent. The initial interval must be positive, and the maximum must be at least as large.

## Environment variables

| Variable | Equivalent flag |
| --- | --- |
| `WAITFOR_RESOURCE` | `-r`, with multiple URLs separated by commas |
| `WAITFOR_ATTEMPTS` | `--attempts` |
| `WAITFOR_INTERVAL` | `--interval` |
| `WAITFOR_MAX_INTERVAL` | `--max-interval` |

Explicit flags win over their corresponding variables. See the [CI example](/command-line/#use-environment-variables).

## Output and exit status

Child stdout and stderr stream together to stdout. The CLI adds no extra newline. Configuration and readiness failures exit with status `1` before starting the command. When the command runs, its exit status is preserved.

See the [CLI source](https://github.com/go-waitfor/cli) and the [versioned release](https://github.com/go-waitfor/cli/releases/tag/v2.0.0).
