---
title: HTTP
weight: 10
schemes: ["http", "https"]
ready: A GET returns a final 2xx or 3xx status
module: github.com/go-waitfor/waitfor-http/v2
cli: true
---

A GET must return a final status between 200 and 399. The default client follows redirects. Choose a health endpoint that reflects readiness. A login page reached after a redirect could otherwise look successful.

```sh
waitfor -r http://localhost:18080/health ./app
```

<!--more-->

Use an alias such as `waithttp` to distinguish this package from Go’s `net/http`.
