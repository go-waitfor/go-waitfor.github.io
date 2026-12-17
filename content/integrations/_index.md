---
title: Integrations
group: Ecosystem
breadcrumbs: false
cascade:
  params:
    breadcrumbs: true
icon: collection
weight: 80
description: "Choose a resource URL, readiness check and Go module."
prev: /custom-checks
next: /standalone
---

The CLI selects a check by URL scheme. The commands below assume the named resource and a local executable, `./app`. In Go, install each module with `go get` and [register its `Use()` configuration](/go-library/).

{{% integration-guide %}}

## Connection strings

Quote URLs containing shell metacharacters. Percent-encode reserved characters in credentials. Avoid putting secrets in command history, process arguments, or logs. In Go, keep the original URLs and probe errors out of application logs.
