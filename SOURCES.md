# Release and source checks

Checked December 17, 2026. All eight tags below are `v2.0.0`.
The [CLI entry point](https://github.com/go-waitfor/cli/blob/b25c8845951286e19d2a7ba98390a3ca8d1c40a2/waitfor/main.go)
registers all six integrations. Its [go.mod](https://github.com/go-waitfor/cli/blob/b25c8845951286e19d2a7ba98390a3ca8d1c40a2/go.mod)
and the Linux amd64 release binary's `go version -m` output agree on the core
and integration versions.

| Source at checked revision | Evidence |
| --- | --- |
| [cli](https://github.com/go-waitfor/cli/tree/b25c8845951286e19d2a7ba98390a3ca8d1c40a2) | Flags, environment bindings, child arguments and output |
| [waitfor](https://github.com/go-waitfor/waitfor/tree/196e0b8a6e381d5a7cacdaec02062c2ee2ad9b46) | Runner, options, retry and cancellation behavior |
| [waitfor-http](https://github.com/go-waitfor/waitfor-http/blob/cf9a8a9ff77c6b5694c3890e79d3b17e251ef7a0/http.go) | `http`, `https` · GET, final status 200–399 |
| [waitfor-postgres](https://github.com/go-waitfor/waitfor-postgres/blob/7a25d762d034b40464783601d49450c3d448589a/postgres.go) | `postgres`, `postgresql` · lib/pq ping |
| [waitfor-mysql](https://github.com/go-waitfor/waitfor-mysql/blob/71f93f8f9d75989a559cfb31d13d3dffc8b05bca/mysql.go) | `mysql` · TCP and PingContext |
| [waitfor-mongodb](https://github.com/go-waitfor/waitfor-mongodb/blob/961b857d70c94ca8c201d2a1ad7b2fc90fb0ef76/mongodb.go) | `mongodb`, `mongodb+srv` · ping primary |
| [waitfor-fs](https://github.com/go-waitfor/waitfor-fs/blob/98d842ebd6a4a77aea6d1f5500683019e77483e1/fs.go) | `file` · stat the path after trimming the scheme from the serialized URL |
| [waitfor-proc](https://github.com/go-waitfor/waitfor-proc/blob/cf992c7ce7e0909ce17fbbee49d85e850985e177/proc.go) | `proc` · exact executable name |

## Installation and defaults

The [release](https://github.com/go-waitfor/cli/releases/tag/v2.0.0) lists six
OS and architecture archives. The Linux amd64 tarball matched the released
[checksums](https://github.com/go-waitfor/cli/releases/download/v2.0.0/checksums.txt)
with SHA-256 `249a4b82d497e6cda58224e48db4f795889338716902985e3e5a9d8f9ed8852a`.
The release reports `waitfor version 2.0.0`. The unmodified tagged source build
omits the version flag.

The CLI tag uses an unversioned module path. The Go proxy rejected both
`github.com/go-waitfor/cli@v2.0.0` and `github.com/go-waitfor/cli/v2@v2.0.0`.
Its [latest version query](https://proxy.golang.org/github.com/go-waitfor/cli/@latest)
returned v1.1.0. The installation guide uses the v2 archive or a checkout of the
tag. Core and all six integrations use versioned `/v2` import paths.

The CLI requires `-r`/`--resource`. Help and the
[core defaults](https://github.com/go-waitfor/waitfor/blob/196e0b8a6e381d5a7cacdaec02062c2ee2ad9b46/options.go)
agree on five attempts, a five-second initial interval and a one-minute maximum.
Core defaults to 1.5× growth, 0.5 jitter, unlimited concurrency and no overall
deadline. The CLI exposes attempts and the two intervals. It has no timeout flag.

## Standalone filesystem command

The [contrib filesystem source](https://github.com/go-waitfor/contrib/tree/4e9102f32e3af0ef2de6569c7a112c93ede44614/fs)
contains a buildable command. At the check date, the repository had no tags or
[releases](https://github.com/go-waitfor/contrib/releases), the
[module list](https://proxy.golang.org/github.com/go-waitfor/contrib/fs/@v/list)
was empty and the proxy rejected `fs/v1.0.0`. Its latest query returned only
`v0.0.0-20261217003050-4e9102f32e3a`. Keep the source example labeled unreleased
until verifying both the tag and distribution channel. The command accepts a
literal native path, defaults to 30 seconds overall and a one-second interval,
and returns 0, 1 or 2.

## Site dependencies and licenses

- [Hextra v0.13.0](https://github.com/imfing/hextra/tree/adf732f8d97cb8e149d4aba232a449d41cd9e38c)
  is pinned by Hugo Modules in `go.mod` and `go.sum`. FlexSearch and Playwright
  are pinned in `package-lock.json`. The site includes Hextra's MIT license and
  FlexSearch's Apache 2.0 license under `/licenses/`.
- [Heroicons v1](https://github.com/tailwindlabs/heroicons/tree/71b15b9e72e0211c5dbb28fb75f280deedaec28d)
  come from Hextra's icon data. See the [MIT license](static/licenses/heroicons.txt).
- The original [light and dark marks](https://github.com/go-waitfor/.github/tree/5c160ffd4d497c447d9bdbc011f98516bc4b422c/brand)
  and the [brand license](static/brand-license.txt) match the upstream files.

When changing the release, check tags, release assets, Go module resolution and
`waitfor --help` again. Update the displayed commands, version badge, integration
metadata and pinned test expectations together. Re-run the checks with each
database before marking a new set of examples verified.
