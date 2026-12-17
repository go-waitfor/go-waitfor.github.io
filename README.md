# go-waitfor.github.io

WaitFor(it) checks dependencies before starting a command or continuing a Go program.
Start with [installation](content/installation.md) and the [local file quick start](content/quick-start.md).
The [Go guide](content/go-library.md) uses the same marker file.
The [standalone path checker](content/standalone.md) is available from source pending its first release.

## Build and check

Use [Hugo Extended 0.171.1](https://github.com/gohugoio/hugo/releases/tag/v0.171.1),
Go 1.26.12, Node.js 22 or later with npm, Git and Make. The Linux job uses Node.js
24.22.3. Checks also need a POSIX shell, curl, tar, GNU sha256sum on Linux amd64,
Chromium system libraries and a free loopback port 18080. Allow access to GitHub,
the Go proxy, npm and the Playwright browser downloads.

```sh
make setup
make build
make check
```

- `make setup` installs the locked npm dependencies and Playwright's Chromium shell.
  On a fresh Ubuntu runner, `make setup PLAYWRIGHT_FLAGS=--with-deps` also installs OS dependencies.
- `make build` generates `public/` for the root of a static host. Use `make serve` while editing.
- `make check` rebuilds, runs Go vet and tests, then checks the rendered site with Chromium.
  Screenshots go to `artifacts/screenshots/`. Generated files stay out of Git.

The [PR workflow](.github/workflows/validate.yml) checks the PR head on Linux.
It uploads `browser-evidence` with the commit, log and screenshots, plus a
`github-pages` artifact containing the site. To review a downloaded Pages artifact,
unzip it in an empty directory and serve the extracted site locally.

```sh
mkdir site
tar -xf artifact.tar -C site
python3 -m http.server 8000 --bind 127.0.0.1 --directory site
```

Open [the local site](http://127.0.0.1:8000/). The workflow has read-only repository
access and ends after packaging.

## What the checks exercise

Go tests parse the rendered HTML, including the contents of both example tabs.
They validate the [public routes and fragments](tests/routes.json), assets and
Hextra search index. They run the install and quick-start commands in temporary
directories, including a failed wait and a child exiting with status 7. Both the
source build and Linux amd64 release get the same checks. Other platforms skip
the archive test. The standalone command builds from its pinned revision.

The suite builds all three complete Go programs. It runs the file and custom
checks and exercises the four Go snippets in context. A local HTTP server,
files, a process and small npm and Go projects supply the other prerequisites.
Browser tests check keyboard search, mobile navigation, section links, tabs,
clipboard contents and page widths in both color modes. A temporary copy of
the content exercises the integration authoring path.

The default job syntax-checks database commands and compiles the homepage Go
program. To run those examples, start the corresponding disposable service on
loopback and select it for one run. The tests supply the child executable.

| Command | Local prerequisite |
| --- | --- |
| `CHECK_DB=postgresql make check` | PostgreSQL on 5432, database `app`, role with access, and appropriate lib/pq environment settings. Also runs both homepage examples. |
| `CHECK_DB=mysql make check` | MySQL on 3306 with a local test user `app` authorized for database `app` without a password. |
| `CHECK_DB=mongodb make check` | MongoDB on 27017 with an accessible primary and no authentication on the isolated test instance. |

## Add an integration

Create one Markdown file in [content/integrations](content/integrations).
Copy [HTTP](content/integrations/http.md) as a starting point. Use a lowercase,
URL-safe filename. The stem becomes the detail path and the overview fragment.

- Set `title`, `weight`, `schemes`, `ready` and the Go import path in `module`.
  Only set `cli: true` for checks registered in the documented CLI release.
- Write the shared description and example before `<!--more-->`. Put extra
  details below it. Clearly identify any service prerequisites or unreleased code.
- Run `make check`. Confirm the overview section, sidebar, detail page and search
  result. The introduction table includes only CLI integrations.

Hextra provides the sidebar, outline, search, tabs, code blocks and color modes.
The introduction is a regular page at `/` so Hextra indexes it. Link-only pages
supply the sidebar groups. Theme hooks, shortcodes and CSS supply the marks,
diagram, integration summaries and topic icons. The search bundle is served
locally. See [source checks and licenses](SOURCES.md) when updating a release.
