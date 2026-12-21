---
title: Cheat sheet — The OpenFjord modeling language
---

# Cheat sheet

> Part of [the OpenFjord modeling language](README.md). All of the syntax is
> on one page, in the default YAML form. [The reference](README.md#reference) gives the exact rules.

## A package

The name of every file in `defs/`, `docs/examples/` and `tests/` ends in `.of.yaml` or `.of.yml`
(in the JSON form, `.of.json`; a package uses one form). The manifest is always YAML:
`package.of.yaml` or `package.of.yml`.

```
my-package/
  package.of.yaml    # required: the manifest
  defs/              # optional: Kind, Link, ValueType, Rule, Action, Actor; docs, in .of.md files
  docs/              # optional: documentation about the package; the tool reads only docs/examples/
    examples/        # optional: Fact; files of facts that describe particular cases
  tests/             # optional: Test, AcceptanceTest
  views/             # optional: View, Stylesheet; how tools present the package; no authority
```

```yaml
# package.of.yaml
package: "@acme/platform"          # required; quoted because of the leading @
version: 0.1.0                     # required
authors:                           # required; one author or more
  - Platform team <platform@acme.example>          # Name <email> (url); email and url are optional
  - { name: Ana Lima, email: ana@acme.example, url: https://acme.example/ana }
rdfNamespace: platform             # required; used only in exported RDF
purpose: knowledge                 # optional: knowledge (the default), for other packages; blueprint, built as code
dependsOn:
  "@acme/org": ^1.2                # 1.2.3 exactly; ^1.2 below the next major (below the next minor in 0.x); ~1.2 below the next minor
exports:
  kinds: [Service]
  links: [ownedBy]
  valueTypes: [Name]
openFor:
  - extend: Service
  - under: readsTable
tags:                                # each label that definitions can carry
  - name: privacy
    description: What a privacy review needs to tell customers which services handle which sorts of data.
```

## A file

```yaml
import:
  - from: file:names.of.yaml                     # relative to this file
    use: [Name]
  - from: pkg:@acme/org                          # must be in dependsOn and exported there
    use: [Team, { name: Region, as: SalesRegion }]

SomeStatement:
  is: Kind        # or Link, ValueType, Rule, Action, Actor; Fact in docs/examples/; Test, AcceptanceTest in tests/
```

The import schemes are `file:` and `pkg:`. A later version can add more.
A file imports each name that it uses but does not define, and no other
name. A file does not import field names.

All free-form text (`definition`, `reads`, `examples`, `says`,
`message`, docs) follows ASD-STE100 Simplified Technical English.

Any statement can also have `future` and `annotations`:

```yaml
CostCenter:
  is: Kind
  future: true                           # a placeholder: it may leave out required keys but is;
                                         # each problem that involves it is a warning, not an error
  annotations:                           # strings for other tools; the language ignores them
    docs.example.com/owner: platform-team   # an optional domain prefix, then a name
    reviewed: "2026-12-01"               # no prefix: for the package's authors; quote what YAML would not read as text
```

## Definitions

```yaml
Service:                                 # UpperCamelCase
  is: Kind
  definition: A program that runs in production and answers requests.   # required
  id: "service/{name}"                   # optional: the form of each id; parts are fields or exactly-1 links
  tags: [privacy]                        # optional; names from package.of.yaml; on any definition
  examples:    [the checkout service]
  notExamples: [a script that a developer runs one time and does not keep]
  fields:
    name:           { type: Name }                       # required by default
    repository:     { type: URL }                        # where the code is
    timeoutSeconds: { type: Seconds, optional: true }
  links:                                 # optional: how many of a link each service has
    ownedBy: exactly 1                   # exactly N | at least N | at most N | none; a link or an inverse name
  docs: [PlatformGuide]                  # optional; names of sections of docs: ## Platform Guide

Account:
  is: Kind
  abstract: true                         # optional: each account is a thing of a kind that extends it; not on a union
  definition: A name and a key that can sign in to the platform.
  fields:
    schedule:                            # an object: each part is required unless optional: true
      type: object
      properties:
        timezone: { type: string, optional: true }
        times:    { type: string }

PublicService:
  is: Kind
  extends: Service                       # optional
  definition: A service that customers call.
  fields:
    availability: { type: Percent }
    status:       { enum: [active, retired], default: active }

Resource:
  is: Kind
  definition: Something that a service needs to do its work.
  oneOf: [Service, Table]                # a union: each resource is exactly one; closed; no fields

dependsOn:                            # lowerCamelCase, two words or more
  is: Link
  from: Service
  to: Service
  reads: "{from} depends on {to}"             # required, with both {from} and {to}
  definition: The first service needs an answer from the second service, directly or through other services.
  chains: true                           # optional: a→b and b→c means a→c
  inverse: neededBy               # optional: the name read the other way

writesTable:
  is: Link
  from: Service
  to: Table
  reads: "{from} writes {to}"
  definition: The service adds, changes or deletes rows of the table.
  under: readsTable                       # optional: every writesTable is a readsTable

Name:
  is: ValueType
  definition: A lowercase identifier for services, tables, data classes and regions.
  type: string
  pattern: "^[a-z][a-z0-9_]*$"
  examples: [payments, eu_west]          # optional; values it allows, and the tool checks each one
  notExamples: [Payments, eu-west]       # optional; values it must not allow

Seconds:
  is: ValueType
  definition: A number of seconds that a service waits for an answer.
  type: integer                          # a type and its keywords
  minimum: 1
  maximum: 3600

URL:
  is: ValueType
  definition: The address of a page on the web.
  type: string
  format: uri                            # an absolute URI, such as https://…

Engineer:
  is: Actor                              # not a kind: no facts, no fields, nothing extends it
  links:                                 # required: one count or more, as in a kind
    memberOfTeam: at least 1             # a link may start or end at an actor; no fact uses it

retireService:                           # lowerCamelCase, two words or more
  is: Action                             # it declares; the tool never runs it
  definition: Stops a service for good, so that no team runs it any more.
  target: Service                        # required: one kind
  takes: [status]                        # optional: fields and links of that kind
  actors: [Engineer]                     # required: actors only
```

A doc is a Markdown file in `defs/`, next to the definitions it tells about.
Its name ends in `.of.md`, and it has no front matter. A `##` heading in
Title Case names its section: `## Platform Guide` gives `PlatformGuide`,
which other files import. A heading in plain words gives no name. The name
belongs to its doc: two docs can have the same one, and `as` renames it in
a file that has the name already. `defs/platform.of.md`:

```markdown
# How the platform runs services

## Platform Guide
```

```yaml
import:
  - from: file:platform.of.md
    use: [PlatformGuide]
```

A doc refers to definitions in standard Markdown:

| Written in a doc | Means |
|---|---|
| `[text](privacy.of.yaml#Name)` | a link to the statement `Name` |
| `![](privacy.of.yaml#Name)` | the statement `Name`, embedded there |
| `![](privacy.of.yaml)` | the whole file, embedded |
| `[text](platform.of.md#platform-guide)` | a link to a section, by the GitHub id of its heading |

By default, the RDF export holds everything. An optional list of tags limits it. Tags do not pass through
`extends` or `under`. The export does not include a reference to an untagged
definition. It also does not include a link whose `from` or `to` kind is
untagged.

Field keywords: `type` (`string` `integer` `number` `boolean` `array` `object`
or a value type), `enum` `const` `default` `pattern` `minLength` `maxLength`
`format` (`date` `date-time` `duration` `uri`) `minimum` `maximum` `items`
`properties` `optional` `oneOf` (variants: exactly one choice matches; object
choices carry a `const` part such as `variant`). The language does not have
`null`, `$ref`, `required`, `anyOf`, `allOf`, `not`, `if`, `then`, `else` or
`additionalProperties`.

## Match and filter

Each rule and each pattern of a test defines its own `match` and `filter`.
They all use the same syntax, but each can change apart from the others.

```yaml
match:                                             # things and links that must exist
  - kind: { name: PublicService, as: $service }    # each variable has exactly one kind item
  - kind: { name: Service, as: $called }
  - link: ownsService                              # a link or an inverse name
    from: Team                                     # a kind alone: nothing else refers to this end
    to:   $service
  - link: dependsOn
    from: $service
    to:   $called                                  # dependsOn chains, so this also finds longer chains
                                                   # in a pattern of a test, an end can also be a fact's id: to: service/checkout
filter:                                            # conditions; all must hold
  - node: $called
    does not equal: { same as: $service }
  - node: $service
    field: status
    equals: { value: active }
```

`indirectly: true` on a link item follows a link that does not chain for one or
more steps.

A match can hold only a kind item. The variable then represents each thing
of the kind:

```yaml
match:
  - kind: { name: PublicService, as: $service }    # each public service in turn
filter:
  - node: $service
    field: availability
    is below: { value: 99.9 }
```

| Comparison | Takes |
|---|---|
| `equals` `does not equal` `is above` `is below` `is at least` `is at most` | `value:` or `same as:` |
| `is one of` | `values: [...]` |
| `is a` | a kind |
| `is set` `is not set` | `true` (only a field) |

A condition on an object field can add `part: variant`, or `part: [a, b]`
for a part in a part.

| Nested | Holds when |
|---|---|
| `at least one: { match, filter }` | it matches at least once |
| `none: { match, filter }` | it never matches |
| `count: { match, filter }` + a comparison word with `value:`, a whole number | the number of matches satisfies the comparison |
| `any of: [conditions]` | one of them holds |

## Rules

```yaml
publicServiceDeclaresItsData:
  is: Rule
  type: constraint
  says: The privacy notice must name each data class that an active public service handles.   # no $ words
  match: [ ... ]
  filter: [ ... ]
  unless: [ ... ]                        # optional; a match is a violation unless these hold
  message: "The privacy notice must tell that {$service} handles {$data}."   # {$service.status}: a field

dataFromTable:
  is: Rule
  type: derivative
  says: A service handles each data class that one of its tables holds.
  match: [ ... ]
  derive:
    - { link: handlesData, from: $service, to: $data }                    # a link
    - { node: $service, becomes: SharedService }                          # a kind
    - { node: $service, field: timeoutSeconds, set to: { value: 30 } }    # a field value

oneLibrary:                              # a constraint with no match: all the facts at once
  is: Rule
  type: constraint
  says: Exactly one library must be defined.
  filter:
    - count: { match: [ { kind: { name: Library } } ] }
      does not equal: { value: 1 }
  message: Exactly one library must be defined.   # no {$...} placeholders
```

A rule has `type: constraint` or `type: derivative`. A constraint has no
`derive`, and a derivative has no `unless` or `message`.

## Tests

```yaml
# docs/examples/personal-data-through-a-call.of.yaml — a file of facts: only facts, and imports
service/checkout:                        # a fact's id
  is: Fact
  kind: PublicService
  fields:
    name: checkout
    repository: https://code.example.com/checkout
    availability: 99.9
  links:
    ownedBy: team/web
    dependsOn: [service/catalog, service/accounts]   # a link: an id, or a list of ids

# tests/examples/some-example.of.yaml — one or more tests
someExample:
  is: Test
  says: What this example shows.
  facts:                                 # this test's own facts; it runs with only these
    - name: service/checkout             # the fact's id; no is: Fact
      kind: PublicService
      fields: { name: checkout, repository: https://code.example.com/checkout, availability: 99.9 }
      links:
        ownedBy: team/web                # a fact of the same test
    - name: team/web
      kind: Team
      fields: { name: web }
  expect:                                # expect: {} means that nothing is rejected
    derived:    [ { link: handlesData, from: service/checkout, to: data/personal } ]
    notDerived: [ { node: service/accounts, becomes: SharedService } ]
    rejected:   [publicServiceDeclaresItsData]      # a constraint rule; a count of a kind is { kind: Service, link: ownedBy }

# tests/terms/write.of.yaml — no facts: what the definitions derive about kinds and links
writeIsARead:
  is: Test
  says: A service that writes a table also reads the table.
  expect:
    derived:
      - { kind: PublicService, is a: Service }        # also: never is, can have
      - { link: writesTable, implies: readsTable }     # also: chains, inverse of
    notDerived:
      - { link: readsTable, implies: writesTable }

# tests/matches/checkout-needs-orders-and-the-database.of.yaml — what a pattern finds in the facts
checkoutNeedsOrdersAndTheDatabase:
  is: Test
  says: The checkout service needs the orders service and the database, directly or through other services.
  facts: [ ... ]
  expect:
    matches:                             # runs after the derivative rules, on this test's facts
      - match:
          - kind: { name: Service, as: $needed }
          - { link: dependsOn, from: service/checkout, to: $needed }   # an end can be a fact's id
        filter: [ ... ]                  # optional; unless: [ ... ] too
        are:                             # exactly these rows, in any order; are: [] finds nothing
          - $needed: service/database
          - $needed: service/orders      # two variables: - { $service: service/checkout, $team: team/web }

# tests/acceptance/daily-backups.of.yaml — what rules cannot check; the tool checks only how it is written
eachTableIsBackedUpEachDay:
  is: AcceptanceTest
  says: The platform makes a backup of each table each day, in a region that allows its data.
  covers: [Backups, Backup, backupOf, backupInAllowedRegion]   # definitions and docs; test --coverage counts them
  given:                                 # what is true before
    - a table that the platform holds
  when: a day ends                       # the one event
  then:                                  # what must be true after
    - the platform has a backup of the table, made on that day
```

## Views

Files of `views/` present the package; nothing depends on them, and
`of-lang check` reports their problems as warnings.

```yaml
# views/privacy.yaml
is: View
title: Privacy                           # optional; without it, the name of the file
description: What a privacy review reads.
stylesheet: printed                      # optional: a stylesheet of views/, or flat, hex or 2.5d; flat by default
show:   [ { tag: privacy } ]             # optional selectors; without show, every definition
hide:   [ { file: defs/names.of.yaml } ] # hides even what show chooses
order:  [defs/table.of.yaml]             # files of defs/, in order
groups:
  - title: Data
    select: [ { kind: Table }, { kind: DataClass } ]
anchors:
  PublicService: { below: Service }      # rightOf, leftOf, above or below another box

# views/printed.yaml
is: Stylesheet
title: Printed
extends: flat                            # flat, hex or 2.5d; flat by default
style:
  - select: { kind: DataClass }          # one selector
    color: crimson                       # also emphasis, collapsed
    emphasis: strong
css: |
  .of-box[data-sort="valueType"] { font-style: italic; }
anchors:                                 # override the view's anchors
  Service:   { x: 0, y: 0 }              # a position
  DataClass: { below: Table, gap: 60 }   # or next to a box, with a gap
```

A selector's conditions all hold: `kind`, `link`, `valueType`, `action`,
`actor`, `extends`, `tag`, `file`, `package`, `future`. `views/default.yaml`
is the view that tools open first.

## How it runs

The derivatives run repeatedly until no new fact follows. `under` and `chains`
also add their facts. Then the constraints and the link counts of the kinds check everything. Anything that is
not stated or derived is false. Every derived fact and every rejection has
its explanation.
