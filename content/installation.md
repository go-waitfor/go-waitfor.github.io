---
title: Installation
group: Getting started
icon: download
weight: 20
description: "Install the waitfor v2.0.0 CLI or add the library to a Go module."
---

Choose the **CLI** to start a command after its dependencies are ready. Choose the [Go library](#go-library) to handle the results in your program. If your script just needs to check one path, build the [unreleased standalone file check](/standalone/) from source.

## Command-line tool

Download an archive and `checksums.txt` from the [v2.0.0 release](https://github.com/go-waitfor/cli/releases/tag/v2.0.0). Choose `amd64` for 64-bit Intel or AMD, or `arm64` for Apple silicon and 64-bit ARM. The binary runs without Go.

| System | Archive for amd64 | Archive for arm64 |
| --- | --- | --- |
| Linux | `waitfor_linux_amd64.tar.gz` | `waitfor_linux_arm64.tar.gz` |
| macOS | `waitfor_darwin_amd64.tar.gz` | `waitfor_darwin_arm64.tar.gz` |
| Windows | `waitfor_windows_amd64.zip` | `waitfor_windows_arm64.zip` |

Compare the archive’s SHA-256 digest with its entry in `checksums.txt` before extracting. Put `waitfor` (Windows uses `waitfor.exe`) on your `PATH`.

On **Linux amd64**, this installs the verified binary in a temporary directory for the current shell. It requires `curl`, GNU `sha256sum` and `tar`.

```sh
bin=$(mktemp -d) && (
  cd "$bin" || exit 1
  url=https://github.com/go-waitfor/cli/releases/download/v2.0.0
  curl -fsSLO "$url/waitfor_linux_amd64.tar.gz" || exit 1
  curl -fsSLO "$url/checksums.txt" || exit 1
  sha256sum --check --ignore-missing checksums.txt || exit 1
  tar -xzf waitfor_linux_amd64.tar.gz waitfor || exit 1
  ./waitfor --version
) && export PATH="$bin:$PATH"
```

Expect `waitfor version 2.0.0`. Keep using the same shell for the [quick start](/quick-start/).

### Build from source

With Git and Go 1.26 or later, start in a fresh directory and install from the tag.

```sh
git clone --depth 1 --branch v2.0.0 https://github.com/go-waitfor/cli.git
go -C cli install ./waitfor
```

Go installs to `GOBIN` or, by default, the `bin` directory under `GOPATH`. Add it to your `PATH`.

The CLI’s v2.0.0 tag still declares the module path `github.com/go-waitfor/cli` without `/v2`. Go rejects that tag for a versioned install, and the CLI’s `@latest` resolves to v1.1.0 at the time of this release check. Use the archive or the tagged checkout above for v2.

## Verify the CLI

```sh
waitfor --help
```

Look for `-r`, `--attempts`, `--interval` and `--max-interval`. The plain source build omits `--version`. [Try a local file check](/quick-start/) with either build.

## Go library

In a Go 1.26 or later project with a `go.mod` file, add the core and the filesystem integration.

```sh
go get github.com/go-waitfor/waitfor/v2@v2.0.0
go get github.com/go-waitfor/waitfor-fs/v2@v2.0.0
```

The core handles concurrency and retries. Each [integration](/integrations/) supplies a check for its own URLs. The [Go guide](/go-library/) starts with an empty directory and a complete program.

## Upgrading from v1

Add `/v2` to both the core and integration imports. Handle the error returned by `waitfor.New` and pass intervals as `time.Duration` values such as `2*time.Second`. A v1 integration’s `ResourceConfig` cannot be passed to a v2 runner.
