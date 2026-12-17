---
title: Process
weight: 60
schemes: ["proc"]
ready: An executable name matches a running process
module: github.com/go-waitfor/waitfor-proc/v2
cli: true
---

Use the exact name reported by the operating system, such as `nginx` on Linux or `node.exe` on Windows. To try it locally, run `sleep 30` in another terminal and check for that process within 30 seconds.

```sh
waitfor -a 1 -r proc://sleep ./app
```

<!--more-->

Some runtimes report a thread name instead of the command you typed. On Linux, compare the name in `/proc/PID/comm` with the URL host. Process presence alone cannot tell you whether the service accepts requests. Add an HTTP check if that matters.
