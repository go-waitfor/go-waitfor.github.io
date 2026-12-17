---
title: Standalone tools
group: Ecosystem
prev: /integrations
next: /cli-reference
icon: cube
weight: 90
description: "Build and use the standalone waitfor-fs command from contrib with literal paths."
---

**Unreleased source example.** The [contrib repository](https://github.com/go-waitfor/contrib) contains `waitfor-fs`, a command that checks one native filesystem path and exits. Your script decides what to run next.

## Build waitfor-fs

As of December 17, 2026, there is no tagged module or downloadable release for this command. These instructions use a [specific source revision](https://github.com/go-waitfor/contrib/tree/4e9102f32e3af0ef2de6569c7a112c93ede44614/fs). Start in a fresh directory with Git, Go 1.26 or later and a POSIX shell.

```sh
git clone https://github.com/go-waitfor/contrib.git
cd contrib
git checkout --detach 4e9102f32e3af0ef2de6569c7a112c93ede44614
bin=$(mktemp -d)
GOWORK=off go -C fs build -mod=readonly -o "$bin/waitfor-fs" ./cmd/waitfor-fs
"$bin/waitfor-fs" --attempts 1 fs/README.md
```

The first check succeeds silently because `fs/README.md` exists. In the same shell, create a marker and use `&&` to run a command only on success.

```sh
touch "$bin/app.ready"
"$bin/waitfor-fs" --timeout 20s --interval 250ms "$bin/app.ready" && echo "Ready"
```

## Path handling

Pass one native path. Quote spaces and use `--` before a filename that starts with a dash. For example, `"$bin/waitfor-fs" -- -ready` checks the literal file named `-ready`.

The general CLI expects a `file://` URL. Its v2 filesystem package treats `%20` literally. The contrib Go package decodes the URL path once. The standalone executable takes native paths directly.

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `--timeout` | `30s` | Deadline for the whole wait |
| `--interval` | `1s` | Initial retry interval |
| `--attempts` | `0` | Unlimited attempts within the deadline |
| `--quiet` | Off | Suppress wait diagnostics |
| `--help`, `-h` | | Print usage |
| `--version` | | Print the command name and version |

## Exit codes

| Status | Meaning |
| --- | --- |
| `0` | The path exists. |
| `1` | The wait failed, timed out, or was canceled. |
| `2` | The arguments or configuration were invalid. |

Use the [general CLI](/command-line/) if you need multiple checks or want waitfor to launch a command for you. See the [filesystem module](https://github.com/go-waitfor/contrib/tree/main/fs) for platform details.
