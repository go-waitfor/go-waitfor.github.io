---
title: Quick start
group: Getting started
next: /command-line
icon: lightning-bolt
weight: 30
description: "Try a local file check, stop a command from starting and inspect a child’s exit status."
---

Run these commands in order in the same interactive Linux or macOS shell with [waitfor installed](/installation/). The only dependency is a file you create yourself.

## Create a test directory

```sh
cd "$(mktemp -d)"
```

## Wait for a file

Simulate a producer that writes a completion marker after a short delay.

```sh
(sleep 1 && touch app.ready) &
waitfor -r file://./app.ready --interval 100ms --max-interval 250ms --attempts 20 echo "Ready"
```

You’ll see `Ready` once. The producer uses `sleep` to simulate work. The CLI starts checking the actual file immediately and runs `echo` once it exists.

## Try a failed check

Leave `missing.ready` absent. Allow only one attempt and ask the child to create a different file.

```sh
waitfor -a 1 -r file://./missing.ready touch child-ran
echo "$?"
test ! -e child-ran && echo "Child did not run"
```

Expect a readiness diagnostic, status `1` and `Child did not run`. The missing dependency prevented `touch` from starting.

## Check the child’s exit status

Reuse the file that exists. This time the child starts and deliberately exits with status `7`.

```sh
waitfor -a 1 -r file://./app.ready sh -c 'exit 7'
echo "$?"
```

The shell prints `7`. Once the child starts, waitfor passes its status through. If you have enabled `set -e`, run the two failure examples in an interactive shell with that option off so you can inspect the status.

## Try your own command

Replace `echo "Ready"` with your executable and its arguments. The equivalent [Go file check](/go-library/#run-a-check) shows how to wait inside your program. To check several dependencies, see [Command line](/command-line/) and [Retries & timeouts](/retries/).
