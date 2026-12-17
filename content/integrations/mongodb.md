---
title: MongoDB
weight: 40
schemes: ["mongodb", "mongodb+srv"]
ready: The primary responds to a ping
module: github.com/go-waitfor/waitfor-mongodb/v2
cli: true
---

Each attempt connects, pings the primary, and disconnects. Use `mongodb` for a standard connection or `mongodb+srv` for DNS discovery.

```sh
waitfor -r mongodb://localhost:27017/app ./app
```

<!--more-->

A secondary alone does not satisfy this check. Use a connection string that allows the driver to discover the primary.
