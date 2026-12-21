---
title: Tests — The OpenFjord modeling language
---

# Tests

> Part of [the reference](../README.md#reference).

A package uses the files in its `tests/` folder to prove that it is correct
(reason 16 in [the design notes](../../docs/design.md#why-ontologies-are-hard-for-software-people)). A file in `tests/` holds
one or more tests. A test holds its own facts, and tells what they must
derive, which constraint rules they must break, and what a pattern must
find in them ([matches](#matches)). A test with no facts tells what the
definitions derive about kinds and links ([derived terms](#derived-terms)).
An acceptance test tells what must be true of the system that the package
describes, where no rule can check it ([acceptance tests](#acceptance-tests)).

## Examples

A test is an example: a set of facts with the outcome that it expects. Its
facts go under `facts`. Each fact there has a `name`, which is its id, and
the keys of a [fact](fact.md), but no `is: Fact`: everything under `facts`
is a fact.

The facts belong to that test alone. The tool runs each test against the
definitions with only the facts of that test: all the
[rules](constraint.md) of the package run on them. Thus, two tests in one file can
each have a fact with the same id, and a fact that one test adds never
changes the result of a different test.

```yaml
# tests/examples/personal-data-through-a-call.of.yaml
import:
  - from: pkg:@acme/org
    use: [Team]
  - from: file:../../defs/team.of.yaml
    use: [dependsOnTeam]
  - from: file:../../defs/service.of.yaml
    use: [Service, PublicService, ownedBy, dependsOn, readsTable, writesTable]
  - from: file:../../defs/table.of.yaml
    use: [Table, DataClass, holdsData]
  - from: file:../../defs/privacy.of.yaml
    use: [handlesData, declaresData]

personalDataThroughACall:
  is: Test
  says: >
    The checkout service depends on the accounts service, which reads a table with
    personal data. The checkout service also writes the payments table, which
    holds payment data. Thus, the checkout service handles personal data and
    payment data. The privacy notice names the two data classes, so the
    service breaks no constraint. The web team depends on the core team.
  facts:
    - name: team/web
      kind: Team
      fields:
        name: web
    - name: team/core
      kind: Team
      fields:
        name: core
    - name: data/personal
      kind: DataClass
      fields:
        name: personal
    - name: data/payment
      kind: DataClass
      fields:
        name: payment
    - name: table/customers
      kind: Table
      fields:
        name: customers
      links:
        holdsData: data/personal
    - name: table/payments
      kind: Table
      fields:
        name: payments
      links:
        holdsData: data/payment
    - name: table/products
      kind: Table
      fields:
        name: products
    - name: service/accounts
      kind: Service
      fields:
        name: accounts
        repository: https://code.example.com/accounts
      links:
        ownedBy: team/core
        readsTable: table/customers
    - name: service/catalog
      kind: Service
      fields:
        name: catalog
        repository: https://code.example.com/catalog
      links:
        ownedBy: team/core
        readsTable: table/products
    - name: service/checkout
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
    - name: service/search
      kind: PublicService
      fields:
        name: search
        repository: https://code.example.com/search
        availability: 99.5
      links:
        ownedBy: team/web
        dependsOn: service/catalog
  expect:
    derived:
      - link: handlesData
        from: service/checkout
        to:   data/personal
      - link: handlesData
        from: service/checkout
        to:   data/payment
      - link: readsTable
        from: service/checkout
        to:   table/payments
      - link: dependsOnTeam
        from: team/web
        to:   team/core
    notDerived:
      - link: handlesData
        from: service/search
        to:   data/personal
      - link: dependsOnTeam
        from: team/core
        to:   team/web
    rejected: []
```

| Key under `expect` | Value |
|---|---|
| `derived` | facts and terms that must hold after the derivative rules run |
| `notDerived` | facts and terms that must not hold |
| `rejected` | all constraint rules, link counts and id forms that the facts must break |
| `matches` | patterns, each with the rows that it must find ([matches](#matches)) |

`expect: {}` expects that the facts break no constraint rule and no count.
Thus, a test can show that a valid case passes. Write two tests for each
rule: one that breaks it, and one that does not.

An item under `rejected` is the name of a constraint rule. For a
[count that a kind states](kind.md#links-of-a-thing), the item has `kind`
and `link`, because a count has no name of its own:
`{ kind: Backup, link: storedIn }`.

A fact under `derived` or `notDerived` has the same form as an item under `derive`,
with ids in place of variables:

| Fact | Written |
|---|---|
| a link | `link`, `from`, `to` |
| a kind | `node`, `becomes` |
| a field value | `node`, `field`, `set to` with `value:` |

- **TS1.** A file in `tests/` MUST hold one or more `Test` or
  `AcceptanceTest` statements. Each `Test` MUST have `says` and `expect`,
  and MAY have `facts`.
- **TS19.** `facts` MUST be a list. Each item MUST have `name` and `kind`,
  MAY have `fields` and `links`, and MUST NOT have `is` or other keys. Two
  facts of one test MUST NOT have the same `name`. The rules for
  [facts](fact.md#rules) apply to each item, and a link names a fact of
  the same test ([FC5](fact.md#rules)).
- **TS2.** The test passes only if all of these are true:
  - every fact and term under `derived` holds
  - no fact or term under `notDerived` holds
  - the facts break exactly the constraint rules and the counts under
    `rejected`
  - each pattern under `matches` finds exactly its rows ([TS10](#matches))
  - every fact obeys its kind ([FC3](fact.md#rules)).

  The tool checks this with only the facts of the test.

  A test with no `rejected` is the same as a test that expects no broken
  constraint rules and no broken counts.
- **TS3.** The file MUST import each link, kind and rule that the test
  names. An item under `rejected` MUST name a constraint rule or a count,
  and not a derivative rule.
- **TS18.** A count under `rejected` MUST have `kind` and `link`, and no
  other key. The kind MUST state a count for that link, and `link` MUST name
  the link in the direction that the kind names it.
- **TS22.** A wrong id under `rejected` MUST have `kind` and `id: true`,
  and no other key. The kind MUST have `id`, or extend a kind that has it
  ([ids of things](kind.md#ids-of-things)).
- **TS15.** A term under `derived` or `notDerived` MUST have one of the
  forms in [derived terms](#derived-terms). A test MAY list only terms. A
  test with no facts MUST list only terms under `expect`, and no
  `rejected` and no `matches`.

## Derived terms

The definitions derive information that is not a fact: what follows for
kinds and links before there are any facts. A test can expect this
information under `derived` and `notDerived`, next to facts or alone:

```yaml
# tests/terms/write.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service, PublicService, ownedBy, dependsOn, readsTable, writesTable]

writeIsARead:
  is: Test
  says: >
    A service that writes a table also reads the table. A public service is
    a service, so a public service can have a team that owns it. A service
    can depend on a service that depends on another service.
  expect:
    derived:
      - kind: PublicService
        is a: Service
      - kind: PublicService
        can have: ownedBy
      - link: writesTable
        implies: readsTable
      - link: dependsOn
        chains: true
    notDerived:
      - link: readsTable
        implies: writesTable
```

| Term | Written | Derived from |
|---|---|---|
| a kind is another kind | `kind`, `is a` | `extends`, in one or more steps, and the kinds that a [union](kind.md#unions) lists |
| two kinds never share a thing | `kind`, `never is` | a union |
| a kind can have a link | `kind`, `can have` | the `from` of the link, or the `to` for an inverse name, with `extends` and unions |
| a link implies another link | `link`, `implies` | `under`, in one or more steps |
| a link chains | `link`, `chains: true` | `chains` |
| a link is another link in the opposite direction | `link`, `inverse of` | the inverse name |

A term names kinds and links only, never ids of facts.

## Matches

A test can tell what a pattern must find in its facts. The pattern goes
under `matches`, in `expect`. It finds things and the links between them,
and it uses conditions to narrow the matches, as the `match`, `filter` and
`unless` of a [constraint rule](constraint.md) do. `are` lists the rows
that the pattern must find. The pattern is written in the test, and it has
no name: nothing else can use it.

```yaml
# tests/matches/checkout-needs-orders-and-the-database.of.yaml
import:
  - from: pkg:@acme/org
    use: [Team]
  - from: file:../../defs/service.of.yaml
    use: [Service, ownedBy, dependsOn]

checkoutNeedsOrdersAndTheDatabase:
  is: Test
  says: The checkout service needs the orders service and the database, directly or through other services.
  facts:
    - name: team/web
      kind: Team
      fields: { name: web }
    - name: service/checkout
      kind: Service
      fields: { name: checkout, repository: https://code.example.com/checkout }
      links:
        ownedBy: team/web
        dependsOn: service/orders
    - name: service/orders
      kind: Service
      fields: { name: orders, repository: https://code.example.com/orders }
      links:
        ownedBy: team/web
        dependsOn: service/database
    - name: service/database
      kind: Service
      fields: { name: database, repository: https://code.example.com/database }
      links:
        ownedBy: team/web
  expect:
    matches:
      - match:
          - kind: { name: Service, as: $needed }
          - link: dependsOn
            from: service/checkout
            to:   $needed
        are:
          - $needed: service/database
          - $needed: service/orders
```

| Key of a pattern | Required | Value |
|---|---|---|
| `match` | yes | the things and the links to find |
| `filter` | no | conditions that narrow the matches |
| `unless` | no | conditions that remove a match |
| `are` | yes | the rows that the pattern must find, or `[]` when it must find nothing |

The pattern runs after the derivative rules of the package, on the facts
of the test: the facts that the test states and the facts that the rules
derive from them. The facts of the test must also pass the constraint
rules, or the test lists the rules that they break under `rejected`.

Each item in `match` is a kind item or a link item, as in a
[constraint rule](constraint.md#match). A kind item, such as
`kind: { name: Service, as: $needed }`, gives a variable to the things of a kind:
the variable represents each thing of that kind in turn. Each variable has
exactly one kind item. A link item is one link that must exist, with
`link`, `from` and `to`. `from` and `to` are each a variable, a kind
alone for a thing that nothing else refers to, or the id of one of the
facts of the test, such as `from: service/checkout`. `indirectly: true` on a
link item follows the link for one or more steps.

`filter` keeps the matches for which each condition holds, and `unless`
removes the matches for which all its conditions hold. The conditions have
the forms of the conditions of a constraint rule
([filter and unless](constraint.md#filter-and-unless)): a comparison word on
a `node` or a `field`, a `part` of an `object` field, `is a`, `is set`,
`is not set`, `any of`, and a nested block with `at least one`, `none` or
`count`.

Each match gives one thing to each variable of the pattern's own `match`:
it is one row. Each row under `are` gives each of these variables the id of
a fact, and gives nothing else. A row with one variable is
`- $needed: service/orders`. A row with two variables is
`- { $service: service/checkout, $team: team/payments }`. The order of the
rows does not matter. Two matches that give the same things to the
variables are one row.

`are: []` tells that the pattern must find nothing. Thus, a test can show
that a case does not occur.

- **TS21.** `matches` MUST be a list. Each item MUST have `match` and
  `are`, MAY have `filter` and `unless`, and MUST NOT have other keys.
- **TS5.** Every item in the `match` of a pattern MUST be a kind item or a
  link item. A kind
  item MUST have `kind` with `name` and `as`. `name` MUST be a kind that the
  file imports, and `as` MUST be a variable. A link item MUST have `link`,
  `from` and `to`, and MAY have `indirectly: true`. `link` MUST be a link, or
  an inverse name, that the file imports.
- **TS6.** Each `from` and each `to` MUST be a variable, a kind, or the id
  of one of the facts of the test. A name that the file defines or imports
  is a kind, and any other text that is not a variable is an id. An id
  MUST be the id of one of the facts that the test states. A
  variable there MUST have a kind item, in the same `match` or in a
  `match` that encloses its nested block. The kind at each end MUST be the kind of
  the link at that end, or a kind that extends it. For a variable, this is
  the kind in its kind item.
- **TS7.** Conditions MUST write a variable alone (`$data`), and every
  variable that they use MUST have a kind item. A variable of a nested block
  MUST NOT be used outside that block.
- **TS8.** A comparison MUST compare values of the same type: two fields that
  name the same value type, or two fields that name no value type and have
  the same built-in type. A literal MUST be a value that the field allows. A
  literal compared with a node without a field MUST be the id of a fact. A
  field MUST be a field of the kind of its node, or of a kind that it
  extends. Two nodes that a condition
  compares without fields MUST have the same kind, or kinds where one
  extends the other.
- **TS9.** `are` MUST be a list. Each row MUST give each variable of the
  pattern's own `match`, and only those variables, and the value of each
  MUST be an id.
- **TS10.** The pattern passes only if the distinct rows that it finds are
  exactly the rows under `are`, in any order. A match for which the
  conditions under `unless` all hold is not a row.
- **TS11.** `part` MAY appear only next to `field`. Each name in `part`
  MUST be a part that the schema of the field defines. For a `oneOf`, one
  or more of the choices MUST define it. The comparison uses the type of
  that part.
- **TS12.** A pattern MUST have `match`, with at least one item. Each
  nested block MUST also have `match`, with at least one item.
- **TS13.** Each variable MUST have exactly one kind item. Two kind items
  in one pattern MUST NOT give the same variable.
- **TS14.** Each variable MUST be used outside its kind item: at two or
  more places, or in a condition or a row. A variable at one link end
  and nowhere else refers to nothing, so that end gives the kind alone. In
  a nested block with no link items, the kind item alone is the use: the
  block finds or counts the things of that kind, and the kind item MAY
  leave out `as`. Everywhere else a kind item MUST have `as`.
- **TS16.** A condition MUST be one of the forms above. `is set` and `is
  not set` MUST name a field. `is a` MUST name a kind.
- **TS17.** `count` MUST have one comparison word: `equals`, `does not
  equal`, `is above`, `is below`, `is at least` or `is at most`. Its value
  MUST be `value:` with a whole number, 0 or more.

## Acceptance tests

A package is the single source of truth about what it describes. Its rules
check facts, but some of its knowledge is not about facts: the steps of a
process, what a system does when something runs, or what a person sees. The
docs tell this knowledge, and an acceptance test states how to check it. The
people who build the system, or the tests of the system itself, check it
against the running system.

An acceptance test names what it covers, and then tells a case in three
parts: what is true before (`given`), the one event (`when`), and what must
be true after (`then`):

```yaml
# tests/acceptance/daily-backups.of.yaml
import:
  - from: file:../../defs/backups.of.yaml
    use: [Backup, backupOf, backupInAllowedRegion]
  - from: file:../../defs/backups.of.md
    use: [Backups]

eachTableIsBackedUpEachDay:
  is: AcceptanceTest
  says: The platform makes a backup of each table each day, in a region that allows its data.
  covers: [Backups, Backup, backupOf, backupInAllowedRegion]
  given:
    - a table that the platform holds
  when: a day ends
  then:
    - the platform has a backup of the table, made on that day
    - the backup is in a region that allows data of its sensitivity
```

| Key | Required | Value |
|---|---|---|
| `is` | yes | `AcceptanceTest` |
| `says` | yes | what the test shows, in one or more sentences |
| `covers` | yes | the definitions and the docs that the test covers |
| `given` | yes | a list of what is true before the event |
| `when` | yes | the one event |
| `then` | yes | a list of what must be true after the event |

The tool checks that an acceptance test is written correctly, and reports
each mistake as an error. It cannot check that the system does what the test
says, so `of-lang test` does not count the test as passed or failed: its
total tells how many acceptance tests it checked. `of-lang test
--coverage` tells, for each rule, how many acceptance tests cover it, and
lists each doc and each action of the package with the acceptance tests
that cover it. Rules cannot test a doc or an action, so a doc or an action
that no acceptance test covers is knowledge that nothing checks.

- **AP1.** An `AcceptanceTest` MUST have `says`, `covers`, `given`, `when`
  and `then`, and no other key.
- **AP2.** `covers` MUST be a list of one or more names. Each name MUST be
  a kind, a link, a rule, an action, an actor or a doc, and the file MUST
  import it.
- **AP3.** `given` and `then` MUST be lists of one or more sentences.
  `when` MUST be one sentence.
