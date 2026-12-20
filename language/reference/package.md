---
title: Packages — The OpenFjord modeling language
---

# Packages

> Part of [the reference](../README.md#reference).

A package is the definitive, authoritative and single source of truth about
what it describes: a domain, a part of a system, or a field of knowledge.
What a reader needs to know about that subject is in the package, and
nowhere else.

A package is also the unit that people version, own, review and depend on.
It holds definitions: kinds, links, value types, constraints and
derivatives. Its `README.md`, which every package has, introduces it. Its docs, next to the
definitions, tell what the definitions cannot say: the reasons, the
processes and the context. Its
examples are facts that describe particular cases. Its tests prove the
definitions, and its acceptance tests state how to check what no rule can
check.

## Layout

```
platform/
  package.of.yaml                  # the manifest
  package.of.lock.yaml             # the exact versions of the dependencies; the tool writes it
  README.md                        # what the package is for, and what it holds
  defs/                            # definitions
    names.of.yaml                     # value types
    service.of.yaml                   # Service and its kinds, their links, the derivative about services
    team.of.yaml                      # the link between teams, and the derivative about teams
    table.of.yaml                     # Table, DataClass, and the link between them
    privacy.of.yaml                   # the privacy topic: its links, derivatives and constraint
    personal-data.of.md               # a doc: why personal data needs care
  docs/                            # documentation about the package
    examples/                         # files of facts that describe particular cases
      personal-data-through-a-call.of.yaml
  views/                           # views and stylesheets, which present the package
    privacy.yaml
    printed.yaml
  packages/                        # packages that this package embeds, one folder each
  tests/                           # tests, which check the definitions
    examples/                         # tests that hold their own facts
    matches/                          # tests of what a pattern finds in their facts
    terms/                            # tests with no facts: derived terms
```

`of-lang pkg init` makes a new package: it asks for the name, the version,
the authors and the RDF namespace, writes the manifest and a `README.md` that
names the package, and makes the folders `defs/` and `tests/`.
`of-lang pkg init -y` accepts the default answers ([`pkg init`](../../cli/README.md#pkg-init)).

- **PK1.** The top level of a package MUST hold the manifest and
  `README.md` ([PK19](#the-readme)). It MAY hold
  the lock file, `defs/`, `docs/`, `packages/`
  ([embedded packages](#embedded-packages)), `tests/` and `views/`
  ([views and stylesheets](view.md)), and MUST NOT hold anything else. A folder with no files is the same as no folder. The manifest
  is a YAML file named `package.of.yaml` or `package.of.yml`, in every form
  of the language. A package MUST NOT hold both. `package.yaml` and
  `package.yml` are the old names of the manifest: the tool MUST refuse a
  package that holds a file with an old name, and say to rename it.
- **PK2.** In `defs/`, `docs/examples/` and `tests/`, the author chooses the layout.
  Files in `defs/`, `docs/examples/` and `tests/` have names that end in `.of.`, then the
  name of the form of the package, such as `.of.yaml`
  ([FL15](files.md#files-and-statements)). A file in `defs/` MAY hold
  definitions of any sort, in any combination. `defs/` also holds the
  [docs](#docs), Markdown files whose names end in `.of.md`. A file in `docs/examples/` holds
  [facts](fact.md), and a file in `tests/` holds [tests](test.md).
- **PK3.** In `defs/`, a definition SHOULD be in the file of its topic:
  - a link, constraint or derivative that concerns one kind, with that kind
  - definitions that serve one topic across several kinds, such as
    privacy, together in one file for that topic
  - a doc next to the file of the definitions that list it in `docs`.
- **PK22.** `docs/` holds documentation about the package, for its readers:
  how to use it, how it is built, its history, and examples. It is not part
  of the knowledge of the package, and nothing in `defs/` refers to it. The
  tool reads only `docs/examples/`, when the package has it: it holds
  [files of facts](fact.md) that describe particular cases, and the tool
  checks them. Like `docs/`, it is optional, and nothing needs it. The tool
  does not read the rest of `docs/`.

## The manifest

```yaml
# package.of.yaml
package: "@acme/platform"         # namespace, then name; quoted, since YAML reserves a leading @
version: 0.1.0
authors:                          # who wrote the package
  - Platform team <platform@acme.example>
rdfNamespace: platform            # used only in exported RDF, never in the files
purpose: knowledge                # knowledge for other packages; a blueprint is built as code
dependsOn:
  "@acme/org": ^1.2               # semantic-version range; package.of.lock.yaml pins the exact version
exports:                          # what other packages may use; the rest is internal
  kinds: [Service, PublicService, SharedService, Table, DataClass]
  links: [ownedBy, dependsOn, readsTable, writesTable, holdsData, handlesData, declaresData, dependsOnTeam]
  valueTypes: [Name, Seconds, Percent, URL]
openFor:                          # extension points: what other packages may add to
  - extend: Service               #   another package may declare a kind of service
  - under: readsTable              #   another package may declare a narrower link under readsTable
tags:                             # the labels that definitions of this package can carry
  - name: privacy
    description: What a privacy review needs to tell customers which services handle which sorts of data.
  - name: backups
    description: What the platform team needs to keep each backup in a region that allows it. Only the platform team uses it, so the package does not export it.
```

| Key | Required | Value |
|---|---|---|
| `package` | yes | the full name of the package |
| `version` | yes | a semantic version, `MAJOR.MINOR.PATCH` |
| `authors` | yes | a list of the people who wrote the package ([authors](#authors)) |
| `rdfNamespace` | yes | the prefix that the tool puts in front of each name in the exported RDF |
| `purpose` | no | `blueprint` or `knowledge` ([purpose](#purpose)); the default is `knowledge` |
| `dependsOn` | no | a mapping from package names to version ranges |
| `exports` | no | the `kinds`, `links`, `valueTypes` and `actors` that other packages can import |
| `openFor` | no | a list of extension points, each `extend: <kind>` or `under: <link>` |
| `tags` | no | a list of [tags](tag.md), each with a `name` and a `description` |

- **PK4.** The manifest MUST have `package`, `version`, `authors` and
  `rdfNamespace`, and MUST NOT have a key that is not in the table.
- **PK5.** `version` MUST be `MAJOR.MINOR.PATCH`, three whole numbers.
- **PK18.** `purpose` MUST be `blueprint` or `knowledge`.
- **PK15.** Each item in `tags` MUST have a `name` and a `description`, and
  no other key. Two items MUST NOT have the same `name`.
- **PK16.** The lock file is a YAML file named `package.of.lock.yaml` or
  `package.of.lock.yml`. It gives the exact version of each package that the
  package depends on, directly or through other packages. The tool writes
  it, and a person MUST NOT edit it. The tool uses the lock file only when it
  checks, tests or exports this package itself. When a different package
  depends on this package, the lock file of that different package decides
  the versions. `package.lock.yaml` and `package.lock.yml` are the old names
  of the lock file: the tool MUST refuse a package that holds a file with an
  old name, and say to rename it.

## Purpose

`purpose` tells what a package is for:

- **`blueprint`**: the package describes a system, or a part of one,
  that people or an agent build as code. The package is the source of truth
  that the code follows. Its definitions tell what the code must keep true,
  its docs tell how the system works, and its acceptance tests are what the
  built system must pass.
- **`knowledge`**: the package is knowledge for other packages to use: a
  domain or a field of knowledge, which other packages import and extend.
  Nothing builds it as code by itself.

A blueprint package can depend on knowledge packages, and on other
blueprint packages whose terms it uses. `of-lang pkg info` shows the
purpose.

## Names and namespaces

A package name can start with a namespace, as in npm: `@acme/platform`
is the package `platform` in the namespace `@acme`.

- **PK6.** A package name MUST be lowercase letters, digits and hyphens,
  with a letter first. An optional namespace can come before the name: `@`,
  then the same characters, then `/`.
- **PK7.** `dependsOn` and `pkg:` imports MUST use the full name, with the
  namespace.

## Authors

`authors` tells who wrote the package. Each author is a name, then an
optional email in angle brackets, then an optional web address in
parentheses:

<!-- snippet: skip, the forms of an author, not the manifest of the example -->
```yaml
authors:
  - Ana Lima <ana@acme.example>
  - Ben Okafor (https://acme.example/ben)
```

An author can also be written out in full, with `name`, `email` and `url`:

<!-- snippet: skip, the forms of an author, not the manifest of the example -->
```yaml
authors:
  - name: Ana Lima
    email: ana@acme.example
    url: https://acme.example/ana
```

The package is the unit of ownership. Its authors own everything in the
package together: definitions, docs, examples and tests. They approve each
change to the package (reasons 7 and 8 in
[the design notes](../../docs/design.md#why-ontologies-are-hard-for-software-people)).
The users choose which packages hold which terms.

- **PK17.** `authors` MUST list one author or more. An author written as
  text MUST start with a name, then MAY have `<` an email `>`, then MAY
  have `(` a web address `)`. An author written as a mapping MUST have
  `name`, MAY have `email` and `url`, and MUST NOT have other keys. An
  email MUST have one `@`. A web address MUST be an absolute URI, with a
  scheme such as `https:`.
- **PK8.** No item in a package has its own authors. Thus, terms that
  different people own MUST be in different packages.

## Dependencies

A version range is one of:

| Range | Means |
|---|---|
| `1.2.3` | exactly 1.2.3 |
| `^1.2`, `^1.2.3` | at least that version, below the next major version (below the next minor version when the major version is 0) |
| `~1.2`, `~1.2.3` | at least that version, below the next minor version |

- **PK9.** The tool MUST find every package in `dependsOn`, and the version
  of each package MUST be in the range.
- **PK10.** Packages MUST NOT depend on each other in a circle.

### Where the tool finds a dependency

The tool looks for each package in `dependsOn` in these places, in this
order, and takes the first that it finds:

1. the `packages/` folder of the package that depends on it;
2. the `packages/` folder of the package that embeds that package, if a
   package embeds it;
3. `.of-lang/packages/` at the root: the folder of the package that the tool
   checks, or of the outermost package that embeds it;
4. `.of-lang/packages/` in the home folder of the user;
5. each folder that `--packages` names
   ([`--packages`](../../cli/README.md#commands)).

In `packages/`, the folder of a package has the last part of its name:
`@viber/core` is in `packages/core/`. In the two `.of-lang/packages/`
folders, which hold packages that no package embeds, the folder of a package
has its full name: `@acme/org` is in `.of-lang/packages/@acme/org/`. With
`--packages`, the tool reads the manifest of each folder in the named folder.

### Embedded packages

A package can embed other packages: it holds each one in a folder of
`packages/`. For example, a meta package gathers the packages of one system,
and its definitions are only the links between them:

```
viber/                             # @viber/all
  package.of.yaml
  README.md
  packages/
    core/                          # @viber/core
    pay/                           # @viber/pay, which depends on @viber/core
```

An embedded package is a package like any other, with its own manifest,
README and version. It finds its own dependencies in its own `packages/`,
then among the packages beside it. The package that embeds it uses it only
as a dependency.

- **PK20.** Each folder in `packages/` MUST hold a package whose name ends
  with the name of the folder, and `dependsOn` of the package that embeds it
  MUST name that package.

## Exports

The definitions of a package are internal if the package does not export
them.

- **PK11.** Every name in `exports` MUST be a definition of the package, and
  of the sort that its list shows. The inverse name of a link MUST NOT be in
  `exports`. The package exports it with its link.
- **PK12.** A package MAY use the definitions of its dependencies: as the
  ends of its own links, in its own unions, and in the `match` and
  conditions of its own constraints and derivatives. It MAY extend a kind,
  or declare a link `under` a link, only where the dependency opens it in
  `openFor`. A derivative MUST NOT add a link, a kind or a field value of a
  different package.
- **PK13.** Every name in `openFor` MUST be a definition of the package:
  `extend` identifies a kind, and `under` identifies a link. `extend` MUST
  NOT identify a kind with `oneOf` ([KD9](kind.md#unions)).
- **PK14.** A new version MUST be at least the step that the change needs.
  The step is the smallest that covers what the change, from the previous
  version, can do to the facts of a package that depends on this one:

  | Step | The change can | Examples |
  |---|---|---|
  | major | reject facts that passed, change what follows, or remove a name that other packages use | remove, rename or stop exporting a definition; add a constraint; change the `match`, `filter` or `unless` of a constraint; add or change a derivative; add a required field; add `abstract: true` to a kind; add a link count to a kind, or make one stricter; narrow a field, a value type, or the `from` or `to` of a link; add `under` or `chains` to a link |
  | minor | add names, and nothing more | add a kind, a link, a value type or an optional field; add a tag; remove a constraint; remove `abstract` from a kind; remove a link count, or make one less strict; export a definition |
  | patch | change only text | `definition`, `reads`, `says`, `message`, `examples`, `notExamples`, `annotations`, docs, files of facts in `docs/examples/`, tests, `authors` |

  A derivative is major because the facts that it adds can make the
  constraints of a different package reject. Removing a constraint is minor,
  because then the package only rejects less.

## Connected definitions

Each definition adds knowledge that the package can use. A kind, a value
type, an actor or a doc that nothing refers to adds no such knowledge: no
rule can use it, and no reader can find it from the rest of the package. A
placeholder for later is a [future](future.md) statement, with
`future: true`.

A definition is connected when a different definition of the package refers
to it:

- the `from` or `to` of a link
- the `oneOf` of a union. The union is connected too.
- `extends`. Both the kind that extends and the kind that it extends are
  connected.
- a rule: a kind in its `match`, in a condition such as `is a`, in a nested
  block, or in `becomes` of `derive`
- the `target` or the `actors` of an action
- the `type` of a field, also in `items`, `properties` and `oneOf`, of a
  kind or of a value type
- the `docs` of a kind or of an action, for a doc ([DC5](#rules-of-docs))

An actor counts a link that starts or ends at it
([AT2](actor.md#actor-rules)), so that link connects it. A name in `exports`
or in `openFor` is connected, because other packages use it. Facts and tests
connect nothing else: a test checks knowledge, and adds none. Each name
resolves through the imports of its file.

- **PK21.** Each kind, value type and actor in `defs/` MUST be connected,
  or MUST have `future: true`. Links, rules and actions always refer to
  something, so this rule does not apply to them. A doc is connected in its
  own way: [DC5](#rules-of-docs) says how.

```
defs/library.of.yaml:2:3: kind Book connects to nothing in the package: no link, union, extends, rule or action refers to it; connect it, or mark it future: true (PK21)
```

## Docs

A doc is a Markdown file in `defs/`, whose name ends in `.of.md`. Docs give
the reasons, the methods and the context (reason 5). A doc sits next to the
definitions it tells about. It has a Markdown link to a definition or embeds
it. Thus, a
reader sees the text and the definitions together:

````markdown
# Personal data

## Personal Data Care

Personal data is data about a person, such as a name or an address. A service
handles each data class of its tables, and each data class that the services
that it depends on handle:

![](privacy.of.yaml#dataFromTable)

![](privacy.of.yaml#dataFromService)

In the past, a customer asked which services had her address. The checkout
service got the address from a different service, and the privacy notice did
not tell the customer. Thus, the privacy notice must name each data class
that a public service handles. Refer to
[publicServiceDeclaresItsData](privacy.of.yaml#publicServiceDeclaresItsData).
````

| Written | Means |
|---|---|
| `[text](path/file.of.yaml#Name)` | a Markdown link to the statement `Name` |
| `![](path/file.of.yaml#Name)` | the statement `Name`, embedded at that position |
| `![](path/file.of.yaml)` | the full file, embedded |

Both forms are standard Markdown. Thus, a viewer that does not know this
convention still shows a Markdown link that works. The part after `#` is the
name of a statement, not a line number. Thus, an embed always shows its
definition, also when the definition moves in the file. The generated page of
each definition lists the docs that have a Markdown link to it or embed it.

### The README

`README.md`, at the top of a package, introduces the package: what it is
for, what it holds, and where a reader starts. A viewer of a repository shows
it when the reader opens the folder of the package. It is a doc: it can have
Markdown links to definitions and to docs, and embed definitions. Its
sections have no names, because it is not in `defs/`: no kind lists it in
`docs`.

- **PK19.** Every package MUST have `README.md` at its top.

### The names of a doc

A section of a doc can have a name among the definitions of the package.
Its `##` heading is in Title Case: each word starts with a capital letter,
and holds only letters and digits. The name is the words of the heading,
with no spaces: `## Personal Data Care` gives `PersonalDataCare`. The name
stands for the section that the heading starts, up to the next `##`
heading. A heading in plain words, such as `## Why personal data needs
care`, has no name, and its words are free to change. A heading of a
different level never gives a name.

```markdown
## Personal Data Care
```

A kind or an action lists the sections that tell more about it in `docs`.
Thus, the generated page of the kind can show them, and a reader of the kind
can find them. A different file uses the name of a section as any other name
of the package: it imports it from the doc.

```yaml
# defs/table.of.yaml
import:
  - from: file:names.of.yaml
    use: [Name]
  - from: file:personal-data.of.md
    use: [PersonalDataCare]

DataClass:
  is: Kind
  tags: [privacy]
  definition: A sort of data that needs care, because the law or a contract protects it.
  examples:
    - personal data
    - payment data
  fields:
    name:
      type: Name
  docs: [PersonalDataCare]
```

One doc can tell about several definitions, each in a section of its own:

````markdown
# Lending rules

## Loan Periods

A member keeps a book for three weeks.

## Late Returns

A member who returns a book late pays a fine.
````

<!-- snippet: skip, the platform example has no doc with two sections; the specs of DC9 check a package with one -->
```yaml
import:
  - from: file:lending.of.md
    use: [LoanPeriods, LateReturns]

Loan:
  is: Kind
  definition: One book lent to one member.
  docs: [LoanPeriods, LateReturns]
```

The name of a section belongs to its doc, not to the whole package. Thus,
two docs can each have `## Overview`, and a doc can have `## Book` in a
package that has the kind `Book`. A file that imports the name of a section
names the doc in `from`, so it always gets that section. In that file, the
name must not be the same as a different name that the file defines or
imports ([FL12](files.md#imports)); `as` gives it a different name:

<!-- snippet: skip, the platform example has no doc with an Overview section; the specs of DC9 check a package with two -->
```yaml
import:
  - from: file:lending.of.md
    use: [{ name: Overview, as: LendingOverview }]
```

In one doc, two sections with the same name are an error.

A doc has no front matter, and no `doc` key: its sections have names.

A doc with no named section is internal: only other docs link to it. For
example, a long doc can move one of its parts to a file of its own, and link
to it.

### Links to a section

A Markdown link can point at a section of a doc: the path of the doc, `#`,
and the id of the heading that starts the section. The id of a heading is
the one that GitHub makes for it. GitLab makes the same id for a heading
with a name, since its words have no punctuation. Thus, a link to a named
section works in any view of the repository on GitHub or GitLab, and the
Markdown has no extra marks. A heading has no other id: of-lang has no
`{#id}`.

| Written | Means |
|---|---|
| `[text](lending.of.md#late-returns)` | a Markdown link to the section under `## Late Returns` |
| `[text](#late-returns)` | a Markdown link to that section, from a different place in the same doc |

- **DC7.** The id of a heading MUST be made from its text, as GitHub makes
  it:
  - The text is what a reader sees: with no `#` marks, no emphasis marks,
    no backticks of code, and the text of a Markdown link, not its target.
  - It is lowercase.
  - Each character that is not a letter, a digit, a space, a hyphen (`-`)
    or an underscore (`_`) is dropped.
  - Each space becomes a hyphen.
  - When a heading before it in the same doc has the same id, the id gets
    `-1`, the next one `-2`, and so on.

  For example, `## Late returns` gets `late-returns`, `## The member's
  card` gets `the-members-card`, and the second `## Notes` of a doc gets
  `notes-1`. `## Late Returns`, which gives the name `LateReturns`, gets
  `late-returns`.
- **DC8.** In a Markdown link to a Markdown file, or to a heading of the
  same doc, the part after `#` MUST be the id of a heading of that doc.
  Thus, a reworded heading has a new id, and `of-lang check` names each
  link that still has the old one.

  ```
  defs/fines.of.md:3:17: lending.of.md has no heading with the id late-fees (DC8)
  ```

### Rules of docs

- **DC1.** Paths MUST be relative to the doc.
- **DC2.** A Markdown link or an embed MUST point to a file that exists. If
  the file is a file of definitions and there is a part after `#`, it MUST
  be the name of a statement in that file. When the file is a Markdown
  file, DC8 says what the part after `#` is.
- **DC3.** A doc MUST NOT have front matter. Its sections have names
  ([DC9](#rules-of-docs)).
- **DC5.** Each doc MUST be connected: a kind or an action lists the name of
  one of its sections in `docs`, an acceptance test covers one, or a
  different doc of `defs/`, or `README.md`, has a Markdown link to it or
  embeds it.
- **DC6.** A doc is internal to its package. `exports` does not list the
  name of a section of a doc, and a different package cannot import it.
- **DC9.** A `##` heading of a doc in `defs/` whose text is in Title Case
  gives the section that it starts a name: the words of the heading, with
  no spaces. The text is what a reader sees (DC7). Title Case is one word
  or more, with one space between two words; each word starts with a
  capital letter, `A` to `Z`, and holds only letters and digits, `a` to `z`,
  `A` to `Z` and `0` to `9`. Any other heading gives no name. Two sections
  of one doc MUST NOT have the same name. The names of a package
  ([FL6](files.md#names)) do not include the names of sections: two docs
  MAY have sections with the same name, and a section MAY have the name
  of a definition.
