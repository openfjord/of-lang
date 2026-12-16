---
title: Files and statements — The OpenFjord modeling language
---

# Files and statements

> Part of [the reference](../README.md#reference).

Packages, the `defs/`, `docs/examples/` and `tests/` folders, files and imports are the same
in every form of the language ([principle 7](../README.md#principles)). Only
the syntax inside a file depends on its form. This page shows the YAML form,
which is the default.

The name of a file ends in `.of.`, then the name of its form: `.of.yaml`
or `.of.yml` for YAML, `.of.json` for JSON. For example, `service.of.yaml`. The ending
tells editors and tools which files are in the language and which form they
use. All the files of one package use the same form. A [doc](package.md#docs)
in `defs/` is Markdown in every form, and its name ends in `.of.md`.

The manifest of a package is different. It is always YAML, whatever the form
of the package, and its name is `package.of.yaml` or `package.of.yml`
([the manifest](package.md#the-manifest)).

In the YAML form, a file is a mapping: an optional `import` block, and then
statements. The key of each statement is its name.

- **FL15.** The name of every file in `defs/`, `docs/examples/` and `tests/` MUST end in
  `.of.`, then an ending of a form that the tool reads: `yaml` or `yml` for
  YAML, `json` for JSON. In `defs/`, the name of a doc ends in `.of.md`.
  Any other file there is an error. The tool does not ignore it.
- **FL18.** All the files in `defs/`, `docs/examples/` and `tests/` of a package MUST use the
  same form. Docs are Markdown in every form.

```yaml
# defs/table.of.yaml
import:
  - from: file:names.of.yaml
    use: [Name]
  - from: file:personal-data.of.md
    use: [PersonalDataCare]

Table:
  is: Kind
  tags: [privacy, backups]
  definition: A set of rows in a database that all have the same columns.
  examples:
    - the customers table
    - the products table
  notExamples:
    - a backup of the customers table, which no service uses
  fields:
    name:
      type: Name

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

holdsData:
  is: Link
  tags: [privacy]
  from: Table
  to: DataClass
  reads: "{from} holds {to}"
  definition: Some columns of the table contain data of this sort.
```

## Statements

The `is:` key of every statement tells what the statement is.

At the top level of a statement, every key belongs to the language. The
names that users choose, such as the names of fields and links, are always
one level lower: under `fields` in a kind, and under `fields` and `links`
in a fact. Thus, a
name that a user chooses never clashes with a key of the language. This
includes keys that a later version of the language adds.

| `is:` | Where | Described in |
|---|---|---|
| `Kind` | `defs/` | [Kinds](kind.md) |
| `Link` | `defs/` | [Links](link.md) |
| `ValueType` | `defs/` | [Value types](kind.md#value-types) |
| `Rule` | `defs/` | [Constraint rules](constraint.md) and [derivative rules](derivative.md) |
| `Action` | `defs/` | [Actions](action.md) |
| `Actor` | `defs/` | [Actors](actor.md) |
| `Fact` | `docs/examples/` | [Facts](fact.md) |
| `Test` | `tests/` | [Tests](test.md) |
| `AcceptanceTest` | `tests/` | [Acceptance tests](test.md#acceptance-tests) |

A `Rule` also has `type`, which tells what sort of rule it is:
`constraint` for a rule that rejects facts, or `derivative` for a rule
that adds facts.

- **FL1.** Every top-level key other than `import` MUST be a statement: a
  mapping with an `is:` key that has a value from the table above.
- **FL21.** A `Rule` MUST have `type`, and its value MUST be `constraint`
  or `derivative`.
- **FL2.** A statement MUST NOT have a key that its page does not list,
  other than `future` ([future statements](future.md)) and `annotations`
  ([annotations](annotations.md)). The
  tool rejects all keys that are not listed, so a misspelled key is an error.
  The tool does not ignore it.
- **FL3.** A file MUST NOT repeat a key in the same mapping.
- **FL4.** Statements in `defs/` MUST be `Kind`, `Link`, `ValueType`,
  `Rule`, `Action` or `Actor`. Statements in `docs/examples/` MUST be
  `Fact`. Statements in `tests/` MUST be `Test` or `AcceptanceTest`. A fact that a
  test uses goes under the `facts` of that test ([tests](test.md#examples)),
  and is not a statement.
- **FL5.** A statement MUST NOT be named `import`.

## Names

| Statement | Written as | Examples |
|---|---|---|
| kind, value type, actor, doc | UpperCamelCase | `Service`, `SharedService`, `Seconds`, `Engineer`, `PersonalDataCare` |
| link, link inverse | lowerCamelCase, two words or more | `ownedBy`, `dependsOn`, `ownsService` |
| rule, test | lowerCamelCase | `publicServiceDeclaresItsData`, `onlyCheckoutHandlesPersonalData` |
| action | lowerCamelCase, two words or more | `createService`, `retireService` |
| fact | an id: any text, usually a path | `service/checkout` |

- **FL6.** Each name in a package MUST be unique, also when case is
  ignored: a package cannot have both `SharedService` and `sharedService`. The
  names of a package are the names of its definitions and the `inverse`
  names of its links. Thus, a link named `ownsService` cannot exist in a
  package where a different link has `inverse: ownsService`.
- **FL7.** Kind, value type, actor and doc names MUST be UpperCamelCase; rule,
  action and test names MUST be lowerCamelCase.
  [LK1](link.md#rules) gives the rule for link names.
- **FL8.** The name of a statement in `docs/examples/` or `tests/`, and the
  name of a fact of a test, MUST NOT be the name of a definition in the
  package, also when case is ignored. Statements in these files are local to
  their file.

## Imports

A file can use a name only if the file defines or imports that name. The
`import` block is at the top of the file. It shows the source of each name:

```yaml
# defs/regions.of.yaml
import:
  - from: file:backups.of.yaml            # a file in this package, relative to this one
    use: [Region]
  - from: pkg:@acme/org                   # another package
    use: [Team, { name: Region, as: SalesRegion }]

runByTeam:
  is: Link
  from: Region
  to: Team
  reads: "{from} is run by {to}"
  definition: The team that runs the databases in the region.

servesSalesRegion:
  is: Link
  from: Region
  to: SalesRegion
  reads: "{from} keeps the data of the customers in {to}"
  definition: The platform keeps the data of the customers of the sales region in the region.
```

Both packages have a kind named `Region`, so the file renames the kind of
the other package to `SalesRegion`.

| Key | Value |
|---|---|
| `from` | the source: a scheme, then a colon, then a value that the scheme defines |
| `use` | a list of names; a name can be `{ name: …, as: … }` to rename it in this file |

The scheme tells where the names come from. The language has two schemes:

| Scheme | Value | Source |
|---|---|---|
| `file:` | a path relative to the importing file, such as `file:../service.of.yaml` from a folder in `defs/` | a file in the same package |
| `pkg:` | the full name of a package | a different package |

The list of schemes can grow. A later version of the language can add a
scheme for a different source. The other import rules apply to all schemes.

- **FL9.** A file MUST import every name that it uses but does not define.
  This includes names from other files of the same package. Thus, the top of
  a file shows all that the file depends on.
- **FL20.** A file MUST NOT import a name that it does not use. Thus, the top
  of a file shows only what the file depends on.
- **FL10.** A `file:` import MUST point to a file in the same package, and
  that file MUST define each name that the import uses. `./` is implied. Use
  `../` only to go to the parent folder.
- **FL11.** A `pkg:` import MUST identify a package that is in the `dependsOn`
  of the importing package. It MUST use only names that the package
  [exports](package.md#exports).
- **FL17.** `from` MUST start with a scheme that the language defines. The
  tool rejects an unknown scheme.
- **FL12.** Two names in one file MUST NOT be the same; use `as` to rename one
  of them.
- **FL13.** A file MAY import the inverse name of a link alone, as for any
  other name. For example, `ownsService` is the inverse of `ownedBy`, and a
  file can import `ownsService` without `ownedBy`.
- **FL14.** Field names are not imported: a field belongs to its kind.
- **FL22.** A file MUST NOT import from itself, directly or through other
  files of its package. Thus, the files of a package never import each other
  in a circle. When two files need the same names, put those names in one of
  them, or in a third file that both import.

The tool names the files of a circle in order, from the file where the
circle starts back to that file. For example:

```text
FL22: files import each other in a circle: defs/books.of.yaml → defs/shelves.of.yaml → defs/books.of.yaml
```

## Free-form text

Some keys take text that people write in their own words. This text follows
ASD-STE100 Simplified Technical English (STE): short sentences, one meaning
for each word, active voice and simple verb tenses.

| Text | Where |
|---|---|
| `definition` | kinds, links, value types |
| `description` | tags in the manifest |
| `reads` | links |
| `examples`, `notExamples` | kinds |
| `says` | rules, tests |
| `message` | constraint rules |
| Markdown | `README.md` and docs in `defs/` |

- **FL16.** All free-form text SHOULD follow ASD-STE100. The tool MAY warn
  about the rules that it can check, such as sentence length and noun
  clusters.

## Ids

Files use plain names, for example `Service` for a kind and
`service/checkout` for a fact. Imports show the source of each name.
An id is a name, not a web address. In the RDF export only, the tool puts
the `rdfNamespace` of the package in front of each name.
