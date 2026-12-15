# AGENTS.md

How to work in this repository. [CONTRIBUTING.md](CONTRIBUTING.md) has the
details of each check; this file says what to do and in what order.

## What this is

of-lang is a modeling language, written in YAML, and `of-lang`, the
command-line tool that checks it. A package of of-lang is meant to be the
definitive, authoritative, single source of truth about a domain, a part of
a system, or a field of knowledge.

| Folder | Holds |
|---|---|
| `language/` | The specification. `language/reference/*.md` has one page for each part of the language, with numbered rules such as **PK18.** |
| `cli/` | The tool, in Go. `cmd/of-lang` is the entry point. The code is split into `controller`, `model`, `dal` and `operator`; the language itself is in `internal/model/internal/`. |
| `cli/test/rules/` | One spec file for each rule of the reference, such as `package/pk18_test.go` |
| `examples/` | Example packages. `platform` is the source of the snippets in the reference. |
| `docs/` | The tutorial (`introduction/`), the by-example pages, and the home page of the site |
| `changelog/` | One file for each major version |
| `scripts/` | The snippets check and the site build |

## The specification comes first

- **The reference is the source of truth.** The code follows it. To change
  what the language means, change the page in `language/reference/` first,
  and then the code.
- **Every rule has an id and a spec.** A new rule gets the next id of its
  page, and a file `cli/test/rules/<area>/<id>_test.go`. In that file, the
  YAML that breaks the rule marks the line with `# breaks <ID>`, and the spec
  checks the exact message.
- **A changed message changes every spec that quotes it.** Search
  `cli/test/` for the old text.

## Every change

1. **Changelog.** Add an entry under the next version in `changelog/v0.md`
   for anything that a user of the language or the tool would notice. Start
   it with the part it touches in bold: `language`, `of-lang`, `examples` or
   `docs`. Links in it must be full URLs, since it becomes the release notes.
2. **Docs that show output.** When the tool's output changes, update the
   tutorial, `cli/README.md` and the by-example pages that show it.
3. **The tool's copy of the docs.** `of-lang docs` embeds the cheat sheet,
   the reference and the by-example pages. After a change to any of them,
   run `scripts/copy_docs.sh`; a test fails while the copy differs.
4. **Checks.** All of these must pass before you commit:

   ```bash
   cd cli && gofmt -l . && go vet ./... && go test -p 2 ./...
   ```

   ```bash
   uv run scripts/check_snippets.py
   ```

   Run the Go tests with `-p 2`, so the machine stays usable.

## Writing

- Write plain, short sentences in the docs and the reference. Keep to the
  words that the pages already use.
- Expand every abbreviation the first time a page uses it.
- Do not invent a term. If something needs a name and the reference has none,
  say the plain thing instead.

## Stay generic

of-lang is for any domain and any project. Nothing in this repository (the
language, the tool, the docs, the examples, the plugin) may assume or refer
to a project that uses it: not the OpenFjord platform, not of-factory, not
the way any one project lays out its specs, its model or its code. Examples
use made-up domains, such as the library of the tutorial. The name of the
language, and the places it is published from (the `openfjord` GitHub
organization, its Homebrew tap and its plugin marketplace), are of-lang's
own and are fine.

## What publishes

- A push to `main` builds the site and runs the snippets check. It publishes
  nothing.
- A tag `vX.Y.Z` publishes a GitHub release and the documentation site. The
  steps are under Releasing in [CONTRIBUTING.md](CONTRIBUTING.md). A release
  is done only once the formula in `openfjord/homebrew-tap` points at the
  new tag.
