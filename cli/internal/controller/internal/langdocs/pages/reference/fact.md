---
title: Facts — The OpenFjord modeling language
---

# Facts

> Part of [the reference](../README.md#reference).

A fact tells what a thing is: its kind, its fields and its links. Facts that
files contain are stated facts. A package states facts in two places:

- A **file of facts** in `docs/examples/` describes a particular case. Each fact
  in it is a statement with `is: Fact`. `of-lang check` with the path of
  a file runs the rules over it.
- A **test** in `tests/` holds its own facts under `facts`
  ([tests](test.md#examples)). Those facts belong to that test alone.

Facts that derivatives add are [derived](#derived-facts). Facts that running
systems write are deferred
(see [the design notes](../../docs/design.md#deferred-facts-at-runtime)).

```yaml
# docs/examples/personal-data-through-a-call.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [PublicService, ownedBy, dependsOn, writesTable]
  - from: file:../../defs/privacy.of.yaml
    use: [declaresData]

service/checkout:
  is: Fact
  kind: PublicService
  fields:
    name: checkout
    repository: https://code.example.com/checkout
    availability: 99.9
  links:
    ownedBy: team/web
    dependsOn: [service/catalog, service/accounts]
    writesTable: table/payments
    declaresData: [data/personal, data/payment]
```

The fact omits `status`, so the service takes the default, `active`. The kind
`PublicService` extends `Service`, so the fact can state `name` and
`ownedBy`.

| Key | Required | Value |
|---|---|---|
| the fact's id | — | the name of the statement: any text, usually a path such as `service/checkout`; when the kind has `id`, the text that its form gives ([ids of things](kind.md#ids-of-things)) |
| `is` | yes | `Fact` |
| `kind` | yes | the kind of the thing |
| `fields` | as the kind tells | the value of each field, by the name of the field |
| `links` | no | for each link, one id or a list of ids |

A fact of a test has the same keys, but no `is`, and its id is under
`name`. Everything under `facts` is a fact:

```yaml
# tests/examples/backup-in-wrong-region.of.yaml
import:
  - from: file:../../defs/table.of.yaml
    use: [Table]
  - from: file:../../defs/backups.of.yaml
    use: [Region, Backup, backupOf, storedIn, backupInAllowedRegion]

backupInWrongRegion:
  is: Test
  says: >
    The backups of the customers table have sensitivity 3. One backup is in
    the European Union, which allows that sensitivity. A second backup is in
    the United States, which allows at most sensitivity 1, so the constraint
    rejects it. The days to delete the backups are after the days that the
    platform made them.
  facts:
    - name: table/customers
      kind: Table
      fields:
        name: customers
    - name: region/eu
      kind: Region
      fields:
        name: eu
        maxSensitivity: 3
    - name: region/us
      kind: Region
      fields:
        name: us
        maxSensitivity: 1
    - name: backup/customers_monday
      kind: Backup
      fields:
        madeOn: 2026-11-16
        deleteOn: 2026-12-14
        sensitivity: 3
      links:
        backupOf: table/customers
        storedIn: region/eu
    - name: backup/customers_tuesday
      kind: Backup
      fields:
        madeOn: 2026-11-17
        deleteOn: 2026-12-15
        sensitivity: 3
      links:
        backupOf: table/customers
        storedIn: region/us
  expect:
    rejected: [backupInAllowedRegion]
```

`of-lang check` checks each file of facts in `docs/examples/` against the
definitions: its imports, the kind and the fields of each fact, and its
links. It does not run the rules over the facts, because a file of facts can
describe a case that breaks a rule on purpose. `of-lang check` with the
path of one file runs them over that file.

## Rules

- **FC1.** A fact MUST name its `kind`, and the kind MUST be imported.
- **FC2.** Each key under `fields` MUST be a field of the kind (inherited
  fields included). Each key under `links` MUST be a link that the file
  imports, and the thing MUST be able to have the link
  ([links of a thing](kind.md#links-of-a-thing)). Fields do not need an
  import, but links do.
- **FC3.** The facts about a thing, stated and derived together, MUST have
  every field that its kind requires, and no field that its kind does not
  list.

  An omitted field takes its `default`, if it has one.
- **FC4.** Each field value MUST be a value that its field allows.
- **FC5.** The value of a link MUST be the id of a fact, or a list of such
  ids. In a file of facts, each of these facts MUST be in the same file. In
  a test, each of these facts MUST be a fact of the same test. Each of these facts MUST be of the kind where the link
  ends, of a kind that extends it, or of a kind that a union there lists. A fact MAY use an inverse name under `links`: `ownsService: service/accounts` on a
  team states the same fact as `ownedBy: team/core` on the
  service.
- **FC6.** Facts define nothing: a fact never declares a kind, a link or a
  field.

## Derived facts

A [derivative](derivative.md) adds a derived fact. The `under` or `chains`
key of a link can also add one ([what links imply](link.md#what-links-imply)).
No file declares a derived fact, because then it is not derived. A derived
fact exists only after the derivatives run, and the tool shows it in its
output ([how the tool shows derived facts](../../cli/README.md#derived-facts)).
A test can expect a derived fact, or expect that it is absent, under `expect`
([tests](test.md#examples)). Constraint rules and the patterns of
tests ([matches](test.md#matches)) see stated facts and derived facts in
the same way.

Each derived fact records why it is true. The record contains the derivative
or declaration that added the fact, what each variable stands for, and the
facts that the derived fact comes from. An explanation shows that record.
