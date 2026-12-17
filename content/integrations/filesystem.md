---
title: Filesystem
weight: 50
schemes: ["file"]
ready: A file or directory exists
module: github.com/go-waitfor/waitfor-fs/v2
cli: true
---

This example waits for both the local `config.json` and the Unix hosts file. It also works with directories. Use `file://./` for paths relative to the current working directory, or three slashes before an absolute Unix path.

```sh
waitfor -r file://./config.json -r file:///etc/hosts ./app
```

<!--more-->

If a file is written in stages, create a separate completion marker once all writes finish. For paths containing spaces, see the [standalone tool](/standalone/#path-handling).
