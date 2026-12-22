# of-lang changelog

One version number covers the whole repository: the language specification,
the `of-lang` tool and the example package. Each release is tagged `vX.Y.Z`.
Versions follow [Semantic Versioning](https://semver.org/). Before 1.0, a
minor version may break what came before.

---

## v0 — The first versions
*2026-11-17 – present*

A modeling language for software people: kinds, links, derivatives,
constraints and tests, written in YAML and checked by a command-line tool.

- **[0.7.0](v0.md#070---2026-12-22)** — value types can have `examples` and `notExamples`, which `check` tests against the schema
- **[0.6.1](v0.md#061---2026-12-21)** — `of-lang test` checks how acceptance tests are written, and no longer lists them as not run
- **[0.6.0](v0.md#060---2026-12-20)** — doc sections named by `##` headings in Title Case, `.of.md` docs in `defs/`, `{$variable.field}` in messages, `indirectly: true` in place of `repeated: true`, `abstract` kinds, `package.of.yaml` as the manifest, and the purposes `blueprint` and `knowledge`
- **[0.5.0](v0.md#050---2026-12-15)** — views and stylesheets, `of-lang ui` with undo and redo, kinds with no facts of their own, a plugin for Claude Code, and no more pending changes
- **[0.4.2](v0.md#042---2026-12-10)** — annotations: keys and strings on any statement, which the language ignores, and how to upgrade with Homebrew
- **[0.4.1](v0.md#041---2026-12-09)** — future statements, which are placeholders whose problems are warnings, not errors
- **[0.4.0](v0.md#040---2026-12-09)** — actors and actions, the form of ids, acceptance tests, a README and a purpose (`app` or `lib`) for each package, and seven commands in place of seventeen
- **[0.3.0](v0.md#030---2026-12-01)** — `Rule` with a type in place of constraints and derivatives, `expect: matches:` in place of questions, link counts on kinds, tests that hold their own facts, an `examples/` folder, a tutorial in ten steps, and new commands to ask what a package defines
- **[0.2.0](v0.md#020---2026-11-19)** — docs and tags in the language, a rule against unused imports, an introduction, the language by example, a second full example about a software product, and a documentation site
- **[0.1.0](v0.md#010---2026-11-17)** — the first public release: the specification, the `of-lang` tool, and a restaurant example package

---

## Versions

| Major | Changelog |
|---|---|
| 0 | [v0.md](v0.md) |
