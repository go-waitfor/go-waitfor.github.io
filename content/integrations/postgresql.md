---
title: PostgreSQL
weight: 20
schemes: ["postgres", "postgresql"]
ready: A database ping succeeds
module: github.com/go-waitfor/waitfor-postgres/v2
cli: true
---

The check connects, pings the database and closes the connection. Both `postgres` and `postgresql` work. This example needs a role with access to `app`. The driver requires TLS by default and reads `PGUSER` and `PGSSLMODE`. The `connect_timeout` value is in seconds.

```sh
waitfor -r 'postgres://localhost:5432/app?connect_timeout=3' ./app
```

<!--more-->

A successful ping says the server accepts connections. If a job depends on migrations, check for their completion separately.
