---
title: of-lang — The OpenFjord modeling language
---

# `of-lang`

A command-line tool for [the OpenFjord modeling language](../language/README.md):
it makes and checks packages, tells what they define, runs their rules over
facts, tells why a fact holds, compares two sets of facts, and runs a
package's tests.

## Install

With [Homebrew](https://brew.sh), from the
[OpenFjord tap](https://github.com/openfjord/homebrew-tap):

```bash
brew install openfjord/tap/of-lang
```

To upgrade, update the tap first, so that Homebrew sees the new release:

```bash
brew update && brew upgrade openfjord/tap/of-lang
```

With Go:

```bash
go install github.com/openfjord/of-lang/cli/cmd/of-lang@latest
```

Or download a binary for macOS or Linux from the
[releases](https://github.com/openfjord/of-lang/releases). `of-lang --version`
prints the installed version, and the [changelog](../CHANGELOG.md) lists what
each version changed.

## Build from source

With Go installed, from the repository root:

```bash
cd cli && go build -o of-lang ./cmd/of-lang
```

The binary embeds the web app of `of-lang ui`, which is in its own
repository, [openfjord/of-lang-ui](https://github.com/openfjord/of-lang-ui).
To build it in, clone that repository next to this one, and build the binary
with the script, which needs [pnpm](https://pnpm.io):

```bash
scripts/embed_ui.sh
```

Without it, `of-lang ui` serves only its API, and a page that says how to
build the app.

## Commands

Nine commands, in four groups: the package, its terms, its facts, and the
language. The
commands work on the package of the current folder: the nearest folder, this
one or one above it, that has a `package.of.yaml`. `run` works on the package
that holds its file of facts. `-C <dir>` runs a command as if in another
folder.

```
of-lang pkg init [-y]
of-lang pkg info
of-lang check [<package-dir>...]
of-lang test [<package-dir>] [--coverage]
of-lang ui [--port <port>] [--no-window]

of-lang explain [--tree]
of-lang explain --rules
of-lang explain <Kind|ValueType|Action>
of-lang explain <ValueType> --value <value>
of-lang explain <Kind> <Kind>

of-lang run <facts-file> [--against <before-file>]
of-lang why <thing> [<link-or-kind> [<object>]] [--facts <facts-file>]

of-lang docs [<page>|<rule>]
of-lang docs --find <text>
```

`pkg` can also be written `package`, as in `of-lang package info`.

| Command | Does |
|---|---|
| `pkg init` | asks for the package name, the version, the authors and the RDF namespace, writes `package.of.yaml` and `README.md`, and makes `defs/`, `docs/examples/` and `tests/`; `-y` accepts each default |
| `pkg info` | the name, the version, the authors and the purpose of the package, what it defines, what it exports, and each package that it depends on, with the names that its files use from it |
| `check` | with packages, or none for the current one: checks the definitions, the docs and the files of facts in `docs/examples/`, but does not run the rules over the facts; `run` does |
| `test` | runs every test in the package's `tests/`, including tests of derived terms and tests of what a pattern finds (`matches`); each test runs with only its own facts. It lists acceptance tests as not run. `--coverage` tells, for each rule, which tests cover it, and for each doc and action, which acceptance tests cover it |
| `ui` | serves a web app that shows the package's definitions, at `http://127.0.0.1:7070` until Ctrl-C, and opens it in a window; `--port` takes a different port, and `0` a free one; `--no-window` only serves. See [the user interface](#the-user-interface) |
| `explain` | with no name: each kind with its definition; `--tree` shows which kinds extend which, and the kinds of each union. `--rules`: each constraint rule with its `says`, and each link count. With one name: the kind, value type or action, with its definition, examples, fields, link counts and id, or the values that it allows, or what the action works on, takes and who can do it; `--value` tells whether a value is a value of the value type, and why not. With two kinds: whether the first is the second, and the shortest chains of links that connect them |
| `run` | derives what follows from a file of facts, checks the constraint rules and the link counts, and lists every derived fact and every rejection. `--against` names a second file of facts, and shows what changes from that file to this one: stated, derived and rejected |
| `why` | with only a thing: the thing, as sentences, with the facts that the rules add to it. With a link and an object (`thing link object`), or a kind (`thing Kind`): why that fact holds |
| `docs` | the language's own documentation, as this version of the tool knows it; it needs no package. With nothing: the list of pages, which are the cheat sheet, each page of the reference and each page of the language by example. With a page, such as `constraint` or `none`: that page. With the id of a rule, such as `FL22`: the rule, with the page and the section that hold it. `--find` lists each line of each page that holds the text, in any case |

| Flag | Means |
|---|---|
| `-C <dir>`, `--dir <dir>` | run as if in `<dir>` |
| `-h`, `--help` | the commands; after a command, that command's arguments and flags |
| `--facts <facts-file>` | for `why`: the file of facts to look at; `why` needs it, since a package has no facts of its own |
| `--packages <dir>` | one more folder to look for dependencies in, after the package's `packages/` and the `.of-lang/packages/` folders ([where the tool finds a dependency](../language/reference/package.md#where-the-tool-finds-a-dependency)); repeatable |
| `--format text\|json` | the output format; `text` by default |
| `--version` | prints the tool's version |
| `--` | the arguments after it are not flags |

A flag with a value takes it as the next argument or after `=`: `--format
json` and `--format=json` are the same.

| Exit code | Means |
|---|---|
| 0 | everything passes |
| 1 | problems found: a check failed, a constraint or a link count rejected something, a test failed, a value is not valid, two kinds are unrelated (neither is the other, and no links connect them), or a fact does not hold |
| 2 | the tool could not run: a bad command line, a file it cannot read, or a name that the package does not have |

## Output

The examples below run in `examples/`: the commands run with `-C`, or in the
folder of the package.

### `pkg init`

It asks each question in turn. The default is in brackets, and Enter accepts
it. The default name is the name of the folder, with the name of the folder
above it as its scope. The default author is the one that git knows.

```
$ mkdir library && cd library
$ of-lang pkg init
package name: (@acme/library)
version: (0.1.0)
authors: Ana Lima <ana@acme.example>
rdf namespace: (library)
made package.of.yaml, README.md, defs/, docs/examples/ and tests/
```

### `pkg info`

`defines` also counts the actions of the package. The names after `uses` come from the imports of the files in `defs/`,
`docs/examples/` and `tests/`.

```
$ of-lang -C platform pkg info
@acme/platform 0.1.0
authors:              Platform team <platform@acme.example>
purpose:              knowledge
defines:              9 kinds, 6 value types, 14 links, 4 constraint rules, 4 derivative rules, 2 docs
exports kinds:        Service, PublicService, SharedService, Table, DataClass
exports links:        ownedBy, dependsOn, readsTable, writesTable, holdsData, handlesData, declaresData, dependsOnTeam
exports value types:  Name, Seconds, Percent, URL
depends on:           @acme/org ^1.2, uses Team, Region
```

### `check`

With packages, or with no argument for the package of the current folder:

```
$ of-lang check platform
ok
```

Each problem is one line, with the file, line and column:

```
$ of-lang check platform
platform/defs/service.of.yaml:53:3: the reads of ownedBy must use both {from} and {to} (LK2)
```

Each problem names the rule it breaks, such as `(LK2)`.

A problem that involves a [future statement](../language/reference/future.md)
starts with `warning:`. A warning does not make `check` exit with 1; only
an error does. Here, the platform example has the placeholder `CostCenter`
from the reference:

```
$ of-lang check platform
platform/defs/service.of.yaml:140:3: warning: CostCenter needs definition: (KD1)
```

`check` takes package folders only. To run the rules over a file of facts,
use `run`.

### `test`

One line per test, with `✓` or `✗`, then a total. An acceptance test has
`○`: the tool does not run it, and counts it as not run. A failure says
what was expected and did not happen. In this example, somebody made the
checkout service write the products table, not the payments table, in the
facts of the test in `tests/examples/personal-data-through-a-call.of.yaml`:

```
$ of-lang -C platform test
○ eachTableIsBackedUpEachDay          not run: an acceptance test of Backups, Backup, backupOf and backupInAllowedRegion
✓ backupInWrongRegion                 rejected by backupInAllowedRegion, as expected
✗ personalDataThroughACall            expected derived, but not: service/checkout handles data/payment
                                      expected derived, but not: service/checkout reads table/payments
✓ serviceWithoutDeclaredData          rejected by publicServiceDeclaresItsData, as expected
✓ catalogCalledByThreeServices        derived as expected
✓ checkoutNeedsOrdersAndTheDatabase   matched as expected
✓ onlyCheckoutHandlesPersonalData     matched as expected
✓ onlyWebStopsWithTheCoreTeam         matched as expected
✓ writeIsARead                        derived as expected
7 passed, 1 failed, 1 not run
```

A test that fails because of a future statement has `!`, not `✗`, and the
total counts it as `failed with a warning`. Such a test does not make `test`
exit with 1.

A pattern under `matches` that finds other rows says which:
`expected a match with $needed: service/orders, but there is none`, or
`matched unexpectedly: $needed: service/catalog`.

`test --coverage` tells how the tests cover each rule.
A test breaks a constraint rule when it expects the rule under `rejected`.
It passes a constraint when it expects nothing under `rejected`, and the
`match` of the constraint, without `filter` and `unless`, finds something in
its facts. A test covers a derivative when it expects, under `derived` or
`notDerived`, a fact of the sort that the derivative adds. It also covers a
derivative when a pattern under `matches` uses, in its `match`, `filter` or
`unless`, a link, a kind or a field that the derivative adds: the test is
listed under "matched by". A pattern that expects `are: []` counts too. An
acceptance test covers each rule that it names under `covers`. Last,
`test --coverage` lists each doc and each action of the package with the
acceptance tests that cover it: no rule can test them.

```
$ of-lang -C platform test --coverage
backupInAllowedRegion          broken by 1 test, passed by none, covered by 1 acceptance test
deleteOnAfterMadeOn            no tests
dataFromTable                  derived by 1 test, not derived by 1 test, matched by 1 test
dataFromService                derived by 1 test, not derived by 1 test, matched by 1 test
publicServiceDeclaresItsData   broken by 1 test, passed by 3 tests
sharedServiceFromCalls         derived by 1 test, not derived by 1 test
serviceHasOneOwner             broken by none, passed by 5 tests
teamDependsOnTeam              derived by 1 test, not derived by 1 test, matched by 1 test
Backups (doc)                  covered by 1 acceptance test
PersonalDataCare (doc)         no acceptance tests
```

`test --coverage` always exits with 0.

### `explain`

With no name, each kind and its definition, in the order of the files. With
`--tree`, how the kinds extend each other; the kinds that a union lists are
next to each other:

```
$ of-lang -C library explain --tree
Book
└─ ReferenceBook
Member
└─ PremiumMember
PartnerLibrary
Loan
Borrower = Member | PartnerLibrary
```

With `--rules`, each constraint rule with its `says`, then each link count, then the `id` of each kind that states one:

```
$ of-lang -C platform explain --rules
backupInAllowedRegion          The platform keeps each backup in a region that allows data of its sensitivity.
deleteOnAfterMadeOn            The day to delete a backup is on or after the day that the platform made it.
publicServiceDeclaresItsData   The privacy notice must name each data class that an active public service handles.
serviceHasOneOwner             Exactly one team owns each service.
Backup: backupOf               exactly 1
Backup: storedIn               exactly 1
```

With one name, the kind, the value type or the action:

```
$ of-lang -C platform explain Service
Service (Kind)
  A program that runs in production and answers requests.
  examples:      the checkout service, the catalog service
  not examples:  a table, which holds data and answers no requests; a script that a developer runs one time and does not keep
  fields:
    name             Name      required
    repository       URL       required
    timeoutSeconds   Seconds   optional
```

```
$ of-lang -C platform explain Name
Name (ValueType)
  A lowercase identifier for services, tables, data classes and regions.
  type:     string
  pattern:  ^[a-z][a-z0-9_]*$
  length:   at most 63 characters
```

A kind also shows the kind it extends, the kinds of a union, and its link
counts, each with its link read for one thing of each kind. A kind with an
`id`, its own or from a kind that it extends, shows it; an `id` from a
broader kind names that kind:

```
$ of-lang -C ids explain Service
Service (Kind)
  A program that runs in production and answers requests.
  id:  {ownedBy}/service/{name}
  fields:
    name      string    required
  links:
    ownedBy   exactly 1   a Service is owned by a Team
```

An actor shows its link counts:

```
$ of-lang -C actions explain DeployAgent
DeployAgent (Actor)
  links:
    actsForTeam   exactly 1   a DeployAgent acts for a Team
```

An action shows the kind that it works on, what it takes, and which actors
can do it:

```
$ of-lang -C actions explain retireService
retireService (Action)
  Stops a service for good, so that nobody runs it any more.
  target:  Service
  takes:   status
  actors:  Engineer, DeployAgent
```

With a value type and `--value`, whether the value is a value of the type:

```
$ of-lang -C platform explain Name --value Checkout
✗ "Checkout" is not a Name: it must match ^[a-z][a-z0-9_]*$
```

A value that the value type allows gives a line with `✓`. A value is read as
YAML, except for a value type of strings, where it is the text as written.
A value that starts with `-` is written with `=`, such as `--value=-5`.

With two kinds, whether the first is the second, and the shortest chains of
links that connect them:

```
$ of-lang -C platform explain Team DataClass
is a:   no: nothing makes a Team a DataClass
links:  Team  —ownsService→  Service  —handlesData→  DataClass
```

```
$ of-lang -C platform explain PublicService Service
is a:   yes: PublicService extends Service
links:  PublicService  —dependsOn→  Service
        PublicService  —neededBy→  Service
```

A link goes `—name→` in its direction, or by its inverse name in the other
direction. A link with no inverse name goes back as `←name—`. `explain` with
two kinds exits with 1 only when the kinds are unrelated: the first is not
the second, and no links connect them.

### `run`

Every derived fact as its `reads` sentence, with what derived it: a derivative, or
`under` or `chains` on a link. Then every rejection, with its message. The
file of facts finds its package: the nearest folder above it with a
`package.of.yaml`.

```
$ of-lang run platform/docs/examples/personal-data-through-a-call.of.yaml
derived:
  service/checkout reads table/payments  (under)
  service/accounts handles data/personal  (derivative dataFromTable)
  service/checkout handles data/payment  (derivative dataFromTable)
  service/checkout handles data/personal  (derivative dataFromService)
  team/web depends on team/core  (derivative teamDependsOnTeam)
rejected:
  nothing
```

```
$ of-lang run platform/docs/examples/service-without-declared-data.of.yaml
derived:
  service/accounts handles data/personal  (derivative dataFromTable)
  service/checkout handles data/personal  (derivative dataFromService)
  team/web depends on team/core  (derivative teamDependsOnTeam)
rejected:
  publicServiceDeclaresItsData: The privacy notice must tell that service/checkout handles data/personal.
```

A broken link count names the kind and the link, then reads the link for
the thing: `Loan.lentBook: loan/1 is for a Book: a Loan needs exactly 1, and
loan/1 has 0`. A problem in the file, such as an import that it does not
use, is listed under `problems:`. A rejection or a problem makes `run` exit
with 1. A rejection or a problem that involves a future statement starts
with `warning:`, and does not.

With `--against`, `run` shows what changes from the other file of facts to
this one, in three parts: facts stated, facts derived, and rejections. `+` is
added, `-` is gone. A field value is a fact of its own, so a changed value
shows as one `-` and one `+`.

In this example, a copy of the file of facts makes the search service depend on the
accounts service and increases its availability. The copy is
`platform/docs/examples/search-with-accounts.of.yaml`.

```
$ of-lang run platform/docs/examples/search-with-accounts.of.yaml --against platform/docs/examples/personal-data-through-a-call.of.yaml
stated:
  + service/search depends on service/accounts
  + service/search has availability 99.9
  - service/search has availability 99.5
derived:
  + service/search handles data/personal
rejected:
  + publicServiceDeclaresItsData: The privacy notice must tell that service/search handles data/personal.
```

`run --against` exits with 0 when both files run: a difference is not a
problem. A problem in either file stops it, and it exits with 1.

### `why`

With only a thing: each fact about it, its kind, its fields and its links,
in both directions. A fact that the file does not state is marked
`(derived)`, or `(default)` for the default of a field.

```
$ of-lang -C library why --facts docs/examples/busy-week.of.yaml member/ana
member/ana is a Member
  name: Ana
  member/ana has loan loan/1
  member/ana has borrowed book/dune      (derived)
```

With a link and an object, or with a kind: the fact, and what made it hold:
a derivative, or `under` or `chains` on a link, with the facts that it used.
A derived fact among them unfolds into its own reason, indented below it. A
stated fact tells where it is written.

```
$ of-lang -C platform why --facts docs/examples/personal-data-through-a-call.of.yaml service/checkout handlesData data/personal
service/checkout handles data/personal
  by dataFromService, because:
    service/checkout depends on service/accounts
    service/accounts handles data/personal
      by dataFromTable, because:
        service/accounts reads table/customers
        table/customers holds data/personal
```

`why` looks at the file of facts that `--facts` names, with what the rules
derive from it. Without `--facts` it stops, and says to name a file: the
files of `docs/examples/` describe particular cases, not the package. A fact
that does not hold gives `does not hold:` and the fact, and exits with 1.

### `docs`

The language's documentation, as this version of the tool knows it: the
cheat sheet, the pages of the [reference](../language/README.md#reference)
and the pages of the [language by example](../docs/by-example/README.md).
It needs no package. With nothing, the list of pages:

```
$ of-lang docs
Cheat sheet:
  cheatsheet            Cheat sheet

Reference:
  action                Actions
  actor                 Actors
...
```

With a page, the page, in Markdown. With the id of a rule, the rule, with
the page and the section that hold it:

```
$ of-lang docs FL22
FL22, in files: Imports

- **FL22.** A file MUST NOT import from itself, directly or through other
  files of its package. Thus, the files of a package never import each other
  in a circle. When two files need the same names, put those names in one of
  them, or in a third file that both import.
```

`--find` lists each line of each page that holds the text, in any case,
after the page and the number of the line:

```
$ of-lang docs --find "is not set"
cheatsheet:203: | `is set` `is not set` | `true` (only a field) |
constraint:255: | `is set`, `is not set` | the field has a value, or has no value (`is set: true`, `is not set: true`) |
constraint:258: thing. A field with no value fails all comparisons except `is not set`.
...
```

### JSON

`--format json` prints the same results as one JSON object, for other tools
to read. A derived link, for example:

```json
{
  "type": "link",
  "sentence": "service/checkout handles data/personal",
  "from": "service/checkout",
  "link": "handlesData",
  "to": "data/personal"
}
```

and a rejection carries the constraint, its message, and what each variable
stood for:

```json
{
  "constraint": "publicServiceDeclaresItsData",
  "message": "The privacy notice must tell that service/checkout handles data/personal.",
  "bindings": [
    { "var": "$data", "id": "data/personal" },
    { "var": "$service", "id": "service/checkout" }
  ]
}
```

For a link count that a kind states, `constraint` is the kind and the link,
such as `Backup.storedIn`, and the one variable is `$thing`. For a wrong id,
`constraint` is the kind whose `id` gives the form, and `id`, such as
`Service.id`, and the one variable is `$thing`. With `explain`, a kind has
`id`, an action has `sort: "Action"`, `target`, `takes` and `actors`, and an
actor has `sort: "Actor"` and `links`.

A problem has `pos`, with `file`, `line` and `column`, `rule` when it names
one, and `message`. A test that fails has `failures`, and each failure has
`message`, with `rule` and `pos` when they apply.

An error that stops a command is a JSON object on the error output, with
`error` and, when the command line is wrong, `usage`:

```json
{
  "error": "unknown flag --nope",
  "usage": "Usage: of-lang check [<package-dir> ...] [flags]\n\n…"
}
```

`--format json --version` gives `{"version": "0.5.0"}`. `--help` is always
text.

### Derived facts

When the tool writes facts out, a derived fact is a fact with
`derived: true`; `derived` is `false` by default. The flag exists only in
the tool's output: the language has no such key, so a file that writes it is
rejected like any unknown key.

A thing that is partly stated and partly derived has two facts under one id:
the stated one, as written, and one derived fact beside it holding only what
was derived, never repeating the stated one. Its `kind` is the kind a
derivative made the thing, or the stated kind if no derivative did.

```yaml
service/catalog:
  is: Fact
  kind: SharedService              # a derivative made it a shared service
  derived: true

service/accounts:
  is: Fact
  kind: Service                    # the stated kind; no derivative changed it
  derived: true
  links:
    handlesData: [data/personal]   # from dataFromTable
```

The tool does not write facts in this form yet.

## Planned outputs

Not built yet. This page describes them so that the language can be judged
by what it produces.

### The change report

A change to a package returns one report, for the facts in its tests and
examples. The report compares the package as it is with an earlier version
of it, such as the one in a git commit. It joins `run --against` and `why`:
what was stated, what newly follows and why, what no longer follows, and
what is rejected.

```
Stated (2)
  + service/checkout depends on service/accounts
  + service/search depends on service/accounts

Derived (3)
  + team/web depends on team/core
      derivative  teamDependsOnTeam
      match   $team = team/web, $service = service/checkout,
              $called = service/accounts, $other = team/core
      links   service/checkout is owned by team/web
              service/checkout depends on service/accounts
              service/accounts is owned by team/core
      filter  team/core does not equal team/web
  + service/checkout handles data/personal
      derivative  dataFromService
  + (1 more, grouped: handlesData)

No longer derived (0)

Rejected (2)
  ✗ publicServiceDeclaresItsData
    The privacy notice must tell that service/checkout handles data/personal.
  ✗ publicServiceDeclaresItsData
    The privacy notice must tell that service/search handles data/personal.
```

Large results are grouped by link, with new kinds of conclusion and
rejections listed first.

### Product's pages

A page per definition for product: the definition, examples and
non-examples, and every constraint and derivative as its
`says`, shown as written.

> **Service** — A program that runs in production and answers requests.
> - Exactly one team owns each service.
> - A service handles each data class that one of its tables holds.
>   *(derivative)*
> - The privacy notice must name each data class that an active public
>   service handles. *(constraint)*
>
> Example: the checkout service. Not a service: a script that a developer
> runs one time and does not keep.

A change to a product-owned package shows the sentences that changed, for
approval on that page.

### The RDF export

RDF (Resource Description Framework), OWL (Web Ontology Language) and SHACL
(Shapes Constraint Language) are generated for exchange and for existing
tools. Nobody writes them.

The export does not translate each statement into one RDF item. One
statement can give many RDF items, or none, and several statements can give
one. The export holds the same knowledge as the package and its
dependencies. The check for this: each test of the
package gets the same result from the exported RDF, with the same example
facts, as from the package.

The export keeps these properties:

- The `from` and `to` of a link are checks. They never give a thing a kind.
- Constraints reject. They never add facts.
- The statements of each package are in their own named graph.
- Each derived fact keeps the reason that it is true.

Each IRI (Internationalized Resource Identifier) is built from the package's
`rdfNamespace` and the definition's name.

`of-lang export <package-dir> [--tags a,b]` writes the export. `--tags`
exports only the definitions carrying at least one of the named
[tags](../language/reference/tag.md); without it, the whole package is
exported. A tagged subset is always complete, because each definition that
a tagged definition refers to has the same tag
([TG5](../language/reference/tag.md#rules)). `of-lang check` rejects a
package that breaks this rule. For example, in the example package,
`PublicService` has the tag `privacy`, so `Percent`, the type of its
`availability` field, must have it too. If somebody removed the tag from
`Percent`:

```
$ of-lang check platform
platform/defs/service.of.yaml:30:10: PublicService has the tag privacy and refers to Percent, which does not have it (TG5)
```

## Planned: a language server

`of-lang lsp` will be a language server, speaking LSP (the Language Server
Protocol) over standard input and output, so any editor that speaks LSP gets
the language with one command to launch. It is one server, depending on no
other language server, including the YAML one.

### Two layers in one server

- **Structure, from a schema.** One JSON Schema per statement type, chosen by
  `is:`, plus one for the manifest (`package.of.yaml` or `package.of.yml`), hand-written and embedded in the
  binary. The schemas are the source of truth for the shape of statements:
  every key, its description, and the fixed words it allows (`is at most`,
  `becomes`). The field keywords are part of them, so a field
  definition is checked and completed like any other part of a statement.
  The checker's structural errors (unknown keys, wrong shapes, words not in
  the list) are this validation, mapped back to a line and column.
- **Meaning, from the checker.** Everything that needs names (imports,
  kinds, links, fields, variables, fact ids, docs links) comes from the same
  loader and checker as `of-lang check`.

```
internal/schema/
  package.schema.json
  kind.schema.json
  link.schema.json
  valuetype.schema.json
  rule.schema.json
  fact.schema.json
  test.schema.json
```

The schemas can also be published for other tools to use; the server never
needs them to.

### What it offers

| Feature | What it does |
|---|---|
| Diagnostics | the check's errors as you type, each with its rule code, linked to that rule in the reference |
| Go to definition | from any name to where it is defined: names in `use:`, `kind:`, `link:`, `extends`, `under`, `type:`, `kind: { name: … }`, fact ids, docs links such as `service.of.yaml#Service`, and a `$variable` to its kind item |
| Find references | where a definition is used, including the docs that link to it or embed it |
| Hover | a key's description from the schema; a definition's `definition`; a link's `reads`; a variable's kind; on a fact, what derivatives add to it |
| Completion | the keys and words the schema allows at that place; after `link:`, the links the file imports; in a link item's `from` and `to`, only variables and kinds that fit that end of the link; in `kind: { name: … }`, only kinds; after `field:`, only fields of that node's kind; a name not yet imported, with its import |
| Code actions | add a missing import; rename a definition and the imports that use it, warning when the name is exported |
| Inlay hints | in test files, the derived facts beside the facts they are about |
| Code lens | run a `Test` from above it |

### What it needs from the tool

1. **Positions for every name,** where it is defined and wherever it is used.
2. **A loader that keeps going after errors,** giving a partial model of a
   broken file, since a file being typed is broken most of the time.
3. **Unsaved files,** read from the editor instead of the disk.
4. **Re-checking the package** after each pause in typing; packages are
   small enough that incremental checking can wait.

### Order

1. The schemas, with structural diagnostics, key completion and hover.
2. Diagnostics from the checker, go to definition, hover on names.
3. Completion of names, adding imports, rename.
4. Inlay hints for derived facts, and running tests from the editor.

## The user interface

**Draft.** `of-lang ui` serves a web app for the package of the current
folder. It listens at 127.0.0.1 only, so nothing outside the machine can
reach the package. It opens the app in an app window of Chrome, Edge,
Chromium or Brave, the first that it finds: a window with no tabs, address
bar or toolbar. Without any of them, the default browser opens the app.
`--no-window` only serves it. The app draws the package's definitions as a map, and
edits them: each change goes to the files of the package, and the package is
checked again after it.

- **The map.** Each package starts closed: a card that shows its
  `README.md`. One arrow joins two packages when links go from one to the
  other, and says how many. Click the title of a package to open it or close
  it, and click the number on an arrow to open both of its packages. The
  address of the page keeps which packages are open. In an open package,
  each file of `defs/` is a band, and each kind, value type, action and
  actor is a box in it, with its fields and the links it counts. The
  definitions the package uses from its dependencies are in a box of their
  own. A package that defines nothing, and only depends on others, is drawn
  as all the packages it reads. Click a box to draw its arrows, and double-click it to zoom in on it. Drag the background or scroll to
  pan, and pinch, or hold Ctrl and scroll, to zoom. Nothing moves when you select
  a box, open or close a package, or hide a tag: a closed package keeps the place it has open. The map starts whole.
  Zoomed out, it shows less: rows and the names of arrows go once they can no longer be read,
  and each box, file and package shows its name, at a size you can read, where the name fits;
  a file or a package names itself in its middle once nothing inside it shows a name. The switches on top hide
  the boxes of a tag. A button at the end of the bar hides the side panel.
- **Views and stylesheets.** The pickers on top open another view of
  `views/`, and draw it with another stylesheet: one of `views/`, or `flat`,
  `hex` or `2.5d`, which come with the tool. The View and Stylesheet tabs
  edit them as YAML and list their problems. Dragging a box pins it: its
  place goes into the stylesheet's `anchors`. So does dragging a package or
  a band by its title. A view drawn with `flat`, `hex` or `2.5d` gets a
  stylesheet of its own the first time you pin something.
- **Editing.** The Selected tab shows the definition as YAML, to edit and
  save, with the rules, kinds, links and docs that name it. It renames a
  definition in every file of the package, comments and all. The Add tab adds
  kinds, links, fields and link counts, with the imports they need.
- **Undo and redo.** The buttons on top, or Cmd+Z and Shift+Cmd+Z (Ctrl
  on Linux and Windows), take back the app's last edit and do it again. The
  tool keeps each edit of the app in a journal, as the files were before
  and after it, in `.of-lang/journal/` of the outermost package. The
  journal is local: a `.gitignore` in that folder keeps it out of version
  control, and it stays when `of-lang ui` stops. It does not hold the
  changes that an editor or anything else makes to the files, so undo stops
  at such a change, and forgets the edits before it.
- **Live.** A change to the files, from the app or from an editor, redraws
  the map. An edit made against files that changed meanwhile is refused, and
  the app reads them again.
- **Problems.** The badge on top counts what `of-lang check` finds; the
  Problems tab lists it.

- [Views and stylesheets](../language/reference/view.md) present a
  package: a view chooses what to show, and a stylesheet how it looks. They
  are YAML files in the package's `views/` folder, which define nothing:
  `of-lang check` reports their problems as warnings.
  [Stylesheets](https://github.com/openfjord/of-lang-ui/blob/main/docs/stylesheets.md)
  tells how the app draws them.
- [The API](api/ui.openapi.yaml) between the server and the app is an
  OpenAPI contract. The Go server code and the app's TypeScript types are
  generated from it. The app keeps a copy of it, in `api/ui.openapi.yaml`
  of its repository: when the contract changes, copy it there unchanged,
  then run `pnpm gen:api` in the app.
- The app is in its own repository,
  [openfjord/of-lang-ui](https://github.com/openfjord/of-lang-ui): React and
  TypeScript, built with Vite.
