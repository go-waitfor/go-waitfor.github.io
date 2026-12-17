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

The [Validate documentation workflow](.github/workflows/validate.yml) runs
`make check` on Linux with read-only repository access. Pull requests to
`main`, including forks, test the exact PR head and stop after packaging.
New commits cancel earlier checks on the same PR.

The `check` job saves `browser-evidence` with `commit.txt`, the check log and
screenshots, plus a `github-pages` artifact containing the tested `public/`
directory. Both expire after 14 days. To review the Pages artifact, unzip it
in an empty directory and serve the extracted site locally.

```sh
mkdir site
tar -xf artifact.tar -C site
python3 -m http.server 8000 --bind 127.0.0.1 --directory site
```

Open [the local site](http://127.0.0.1:8000/).

## Publish to GitHub Pages

Before the first release, a maintainer should set **Build and deployment → Source**
to **GitHub Actions** in [Settings → Pages](https://github.com/go-waitfor/go-waitfor.github.io/settings/pages).
In [Settings → Environments](https://github.com/go-waitfor/go-waitfor.github.io/settings/environments),
create or edit `github-pages`. Under **Deployment branches and tags**, choose
**Selected branches and tags** and allow only the branch `main`. Leave tags disabled.

Each push to `main` and each manual run on `main` checks the triggering commit.
Only after checks and packaging succeed can the `deploy` job publish that run's
`github-pages` artifact. Only this job has Pages and OIDC write permissions.

Deployments queue separately from PR checks. A new push leaves an active
deployment running. Once a queued job gets its turn, it reads the current
`main` SHA immediately before publishing. If the lookup fails or the SHA has
changed, the job fails without publishing. This also prevents an old rerun
from overwriting a newer release. If `main` advances after the comparison,
the active deployment can finish before the newer one runs.

- **Redeploy** the current revision from [Actions → Validate documentation](https://github.com/go-waitfor/go-waitfor.github.io/actions/workflows/validate.yml).
  Choose **Run workflow**, select `main` and run the workflow. This checks and
  packages the current commit again, even if an earlier artifact has expired.
- **Roll back** by reverting the faulty change in a pull request. Review and
  merge the revert so the normal `main` workflow publishes the corrected site.

### First release checklist

After merge and a successful deployment, verify the following.

- [ ] Match the `github-pages` deployment SHA to the intended `main` commit and
      `commit.txt` in the same run's `browser-evidence`.
- [ ] Open the [homepage](https://go-waitfor.github.io/) and confirm the layout
      and code styles load in light and dark modes.
- [ ] Follow the [quick start](https://go-waitfor.github.io/quick-start/) and run the file example.
- [ ] Search for `PostgreSQL` and open its integration guide.
- [ ] Load the [HTTP integration](https://go-waitfor.github.io/integrations/http/)
      directly and refresh to confirm the nested URL works.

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
