---
title: MySQL
weight: 30
schemes: ["mysql"]
ready: A database ping over TCP succeeds
module: github.com/go-waitfor/waitfor-mysql/v2
cli: true
---

This example assumes a local test server where the `app` user can access the `app` database without a password. The driver opens a TCP connection, selects the database if given, and calls `PingContext`. The driver accepts `timeout`, `readTimeout`, and `writeTimeout` durations.

```sh
waitfor -r 'mysql://app@localhost:3306/app?timeout=3s' ./app
```

<!--more-->

If the host or port is omitted, the driver uses `localhost` and port `3306`. Quote connection strings containing `&` so that your shell passes the entire URL.
