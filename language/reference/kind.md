---
title: Kinds, fields and value types — The OpenFjord modeling language
---

# Kinds, fields and value types

> Part of [the reference](../README.md#reference).

A kind is a category of things, for example a service, a table or a
data class. A kind tells what the thing is and gives examples of it. It also
lists the fields of the thing.

```yaml
# defs/service.of.yaml
Service:
  is: Kind
  tags: [privacy]
  definition: A program that runs in production and answers requests.
  examples:
    - the checkout service
    - the catalog service
  notExamples:
    - a table, which holds data and answers no requests
    - a script that a developer runs one time and does not keep
  fields:
    name:
      type: Name
    repository:
      type: URL
    timeoutSeconds:
      type: Seconds
      optional: true

PublicService:
  is: Kind
  tags: [privacy]
  extends: Service
  definition: A service that customers call.
  examples:
    - the checkout service
  notExamples:
    - the catalog service, which only other services call
  fields:
    availability:
      type: Percent
    status:
      enum: [active, retired]
      default: active
```

| Key | Required | Value |
|---|---|---|
| `is` | yes | `Kind` |
| `definition` | yes | one sentence that tells what the kind is |
| `extends` | no | the broader kind; this kind is a narrower sort of it |
| `oneOf` | no | the kinds that together make up this kind, with no overlap ([unions](#unions)) |
| `abstract` | no | `true` when each thing of the kind is a thing of a kind that extends it ([abstract kinds](#abstract-kinds)) |
| `examples` | no | a list of things of this kind, in words |
| `notExamples` | no | a list of things that look like things of this kind, but are not |
| `fields` | no | the [fields](#fields) of the kind, by name |
| `links` | no | for a link that has a count, how many of the link each thing of the kind has ([links of a thing](#links-of-a-thing)) |
| `id` | no | the form of the id of each thing of the kind, made from its fields and links ([ids of things](#ids-of-things)) |
| `tags` | no | the [tags](tag.md) that the kind belongs to |
| `docs` | no | the names of the sections of [docs](package.md#docs) that tell more about the kind |

## Kind rules

- **KD1.** A kind MUST have a `definition`.
- **KD2.** `extends` MUST name a kind. A kind MUST NOT extend itself,
  directly or through other kinds.
- **KD3.** When kind B extends kind A:
  - B has every field and every link count of A.
  - B MAY add fields and link counts of its own.
  - Each thing of kind B is also a thing of kind A.

  For example, `PublicService` extends `Service`. A public service has the
  fields and links of a service, and also an availability. Each public
  service is also a service.
- **KD13.** A kind MUST NOT declare a field with the name of a field of a
  kind that it extends, directly or through other kinds. A rule that is
  stricter for the narrower kind goes in a [constraint](constraint.md), for
  example "each public service must have a timeout".
- **KD14.** Each name in `docs` MUST be a [doc](package.md#docs) of the
  same package, which the file imports: the name of a
  section of a doc ([the names of a doc](package.md#the-names-of-a-doc)).

## Abstract kinds

Sometimes each thing of a kind is a thing of one of its narrower kinds, and
the kind gives them their shared fields and links. For example, each account
belongs to a person or to a program. An account that is neither is a
mistake. `abstract: true` states this: the kind is abstract, and has no
facts of its own.

<!-- snippet: skip, the platform example has no abstract kind; the specs of KD25 check a package with one -->
```yaml
# defs/accounts.of.yaml
Account:
  is: Kind
  abstract: true
  definition: A name and a key that can sign in to the platform.
  fields:
    name:
      type: Name

PersonAccount:
  is: Kind
  extends: Account
  definition: An account that one person signs in with.

RobotAccount:
  is: Kind
  extends: Account
  definition: An account that a program signs in with.
```

A fact names `PersonAccount` or `RobotAccount`, never `Account`. A link, a
match or a condition can still use `Account`, where an account of either
kind can occur.

A [union](#unions) gives one name to kinds that share nothing. An abstract
kind gives its fields and links to the kinds that extend it.

- **KD24.** `abstract` MUST be `true` or `false`. It applies to the
  kind that states it, and not to the kinds that extend it.
- **KD25.** A fact MUST NOT name an abstract kind as its
  `kind`, and a derivative MUST NOT name it in `becomes`. They name a kind
  that extends it.
- **KD26.** A kind with `oneOf` MUST NOT have `abstract`, because a
  union already has no facts of its own ([KD10](#unions)).

## Links of a thing

Each [link](link.md) names the kind where it starts and the kind where it
ends. A thing can have each link that starts at its kind, at a kind that its
kind extends, or at a union that lists its kind or a kind that it extends.

A kind does not list its links. It names a link only to tell how many of the
link each thing of the kind has. `links` gives each such link a count:

```yaml
# defs/backups.of.yaml
Backup:
  is: Kind
  tags: [backups]
  definition: A copy of one table that the platform made on one day.
  examples:
    - the copy of the customers table that the platform made on Monday
  notExamples:
    - the customers table itself, which services use
  fields:
    madeOn:
      type: Day
    deleteOn:
      type: Day
    sensitivity:
      type: Sensitivity
  links:
    backupOf: exactly 1
    storedIn: exactly 1
  docs: [Backups]
```

A backup of no table is an error, and so is a backup that is stored in two
regions. A link that the kind does not name can occur any number of times,
or not at all.

| Count | Each thing of the kind has |
|---|---|
| `exactly N` | N of the link |
| `at least N` | N or more of the link |
| `at most N` | N or fewer of the link |
| `none` | no such link |

A name under `links` is a link that starts at the kind, or an inverse name
of a link that ends at the kind. With an inverse name, the count is for the
things at the end of the link. For example, `ownsService: at least 1` in the
kind `Team` tells that each team owns one or more services.

The tool counts when the constraints run, after the derivatives. It counts
the different things at the other end of the link, stated and derived
together. Thus a link that a derivative adds counts, and so does a link that
`under` or `chains` implies.

A count has no message of its own. The tool writes the message from the
`reads` sentence of the link, and names the count by its kind and its link:

```
rejected:
  Backup.storedIn: backup/customers_monday is stored in a Region: a Backup needs exactly 1, and backup/customers_monday has 0
```

A [test](test.md#examples) expects a broken count with `kind` and `link`
under `rejected`.

A count tells how many of one link a thing has, and no more. A
[constraint](constraint.md) with `count` tells the rest: a count that holds
only on a condition, a count of matches with more than one link, and a rule
that needs a message of its own.

- **KD15.** Each name under `links` MUST be a link or an inverse name that
  the file defines or imports. A link MUST start at the kind, at a kind that
  it extends, or at a union that lists one of them. A link with an inverse
  name MUST end there. A kind MUST NOT name the same link two times.
- **KD16.** A count MUST be `exactly N`, `at least N`, `at most N` or
  `none`, where N is a whole number of 1 or more.
- **KD17.** After the derivatives run, each thing of the kind MUST have a
  number of the link that the count allows. The tool counts the different
  things at the other end of the link, stated and derived together.
- **KD18.** When kind B extends kind A, and A has a count for a link, B MAY
  give a count for the same link. Then each number that the count of B
  allows MUST be a number that the count of A allows. The same applies to a
  kind and a union that lists it.
- **KD19.** A kind with `oneOf` MAY have `links`. Each count applies to
  each thing of a listed kind, and each listed kind MUST be able to have the
  link.

Every field is required, unless it has `optional: true` or a `default`
([FD3](#field-rules)).

## Ids of things

The id of a fact is its name, such as `service/checkout`. By default, any
text is an id. A kind can tell the form of the ids of its things with `id`.
The form is text with parts in braces. Each part names a field or a link of
the thing:

<!-- snippet: skip, the facts of the platform example have ids of other forms; the by-example page on ids checks a package with id -->
```yaml
# defs/backups.of.yaml
Backup:
  is: Kind
  definition: A copy of one table that the platform made on one day.
  id: "{backupOf}/backup/{madeOn}"
  fields:
    madeOn:
      type: Day
  links:
    backupOf: exactly 1
```

<!-- snippet: skip, the facts of the platform example have ids of other forms; the by-example page on ids checks a package with id -->
```yaml
# defs/table.of.yaml
Table:
  is: Kind
  definition: A set of rows in a database that all have the same columns.
  id: "table/{name}"
  fields:
    name:
      type: Name
```

A field part gives the value of the field, or its default when the fact
does not state it. A link part gives the id of the
thing at the other end of the link. Thus, an id can start with the id of
the thing that holds it. The backup of the customers table that the
platform made on 3 March 2026 has the id
`table/customers/backup/2026-03-03`.

The tool checks the id of each fact against the form. A table with the id
`tables/customers`, or with the id `table/orders` and the name `customers`,
is an error. A [test](test.md#examples) expects a wrong id with `kind` and
`id: true` under `rejected`.

- **KD20.** `id` MUST be text with one part in braces or more. Each part
  MUST name a field or a link of the kind, or of a kind that it extends.
  Text outside the parts is fixed.
- **KD21.** A field part MUST name a field that is required or has a
  `default`, so that each thing has a value for each part. A part never
  drops out of an id. The type of the field MUST be `string` or
  `integer`, or a value type of one of the two. A link part MUST name a link that the kind, or a kind
  that it extends, counts as `exactly 1`
  ([links of a thing](#links-of-a-thing)).
- **KD22.** A kind that extends a kind with `id` has the same `id`, unless
  it states an `id` of its own. Then its own `id` replaces the `id` of the
  broader kind for its things. A union MUST NOT have `id`.
- **KD23.** After the derivatives run, the id of each thing of a kind with
  `id` MUST be the form, with the value of each field part, and the id of
  the thing at the other end of each link part, in place of the part.

## Unions

Sometimes a kind is exactly one of a fixed list of kinds, and nothing else.
For example, the thing that a service needs is a service or a table. Each
resource is one of the two, and never both. `oneOf` states this:

```yaml
# defs/service.of.yaml
Resource:
  is: Kind
  definition: Something that a service needs to do its work.
  oneOf: [Service, Table]

needsResource:
  is: Link
  from: Service
  to: Resource
  reads: "{from} needs {to}"
  definition: The service cannot do its work without the resource.
```

`Service` and `Table` do not extend `Resource`, and they do not get anything
from it. `Resource` gives a name to the two kinds together. Thus, a link, a
match or a condition can use `Resource` where a service or a table can
occur.

Each thing of a listed kind is also a thing of the union kind. Each rule
that accepts a narrower kind in place of a kind also accepts a listed kind
in place of its union kind. For example, `needsResource` can link a
service to a table.

An alert shows a different use. It is one message that tells people about a
problem in production. An alert goes to one target: a pager or a chat
channel.

```yaml
# defs/alerts.of.yaml
Pager:
  is: Kind
  definition: A device that wakes the person who is on call.

ChatChannel:
  is: Kind
  definition: A place in the chat tool where a team reads messages.

AlertTarget:
  is: Kind
  definition: The place that gets an alert.
  oneOf: [Pager, ChatChannel]

Alert:
  is: Kind
  definition: One message that tells people about a problem in production.

sentToTarget:
  is: Link
  from: Alert
  to: AlertTarget
  reads: "{from} is sent to {to}"
  definition: The target that gets the alert.
```

An alert can go to a pager or to a chat channel. A target is
never both, because each target is exactly one listed kind. An alert
cannot go to a service, because a service is not a target. The kind where the link starts can state that each
alert goes to exactly one target
([links of a thing](#links-of-a-thing)).

A union is closed and final. Only the statement itself lists its kinds. No
other kind, and no other package, can add a kind to it. No kind extends a
union, and a union extends no kind.

- **KD7.** `oneOf` MUST list two or more kinds. A listed kind MUST NOT extend a
  different listed kind, directly or through other kinds, because then each
  thing of the narrower kind is two listed kinds at once.
- **KD8.** A kind with `oneOf` MUST NOT have `fields`. Its listed kinds
  keep their own fields. It MAY have `links` ([KD19](#links-of-a-thing)).
- **KD9.** A kind MUST NOT extend a kind with `oneOf`.
- **KD10.** A fact MUST NOT name a kind with `oneOf` as its `kind`, and a
  derivative MUST NOT name it in `becomes`. They name one of the listed
  kinds.
- **KD11.** After the derivatives run, each thing of a union kind MUST be a
  thing of exactly one listed kind. The tool rejects a thing that a
  derivative makes a thing of two listed kinds.
- **KD12.** A kind with `oneOf` MUST NOT have `extends`.

## Fields

A field is a value of the thing itself, for example a name, an availability or a
number of seconds. A subset of JSON Schema describes each field, and each keyword
has the meaning that JSON Schema gives it. Only field values use JSON Schema.
Kinds, links, constraints and derivatives use the syntax of the language
itself, because JSON Schema describes one document and has no links between
things.

```yaml
# defs/jobs.of.yaml
import:
  - from: file:names.of.yaml
    use: [Name]

Job:
  is: Kind
  definition: A program that runs at set times and then stops, and that answers no requests.
  fields:
    name:
      type: Name                 # a value type, imported
    status:
      enum: [active, retired]
      default: active
    attempts:
      type: integer
      minimum: 1
      optional: true
    schedule:
      type: object
      properties:
        timezone: { type: string, optional: true }
        times:    { type: string }
```

### Keywords

| Keyword | For |
|---|---|
| `type`: `string`, `integer`, `number`, `boolean`, `array`, `object`, or a value type's name | the type of the value |
| `enum`, `const`, `default` | fixed values |
| `pattern`, `minLength`, `maxLength`, `format` (`date`, `date-time`, `duration`, `uri`) | text |
| `minimum`, `maximum` | numbers |
| `items` | the values of an `array` |
| `properties` | the parts of an `object` |
| `oneOf` | [variants](#variants): the value matches exactly one of the listed schemas |
| `optional: true` | a fact can omit the field |

There are five differences from JSON Schema. Each difference agrees with a
decision in a different part of the language:

| JSON Schema | Here | Why |
|---|---|---|
| `required: [ … ]` lists required parts | every field and every part of an `object` is required, unless it has `optional: true` | required is the default in all places |
| `$ref` refers to a different schema | `type: Name` names an imported value type | names come from imports |
| `null` is a type | there is no null type | a field with no value has no value; there is no third state |
| `oneOf`, `anyOf`, `allOf`, `not`, `if`/`then`/`else` combine schemas | only `oneOf` | `oneOf` gives variants; value types give reuse; conditional logic goes in constraints |
| `additionalProperties` controls if parts that are not listed are allowed | always false | the language rejects all items that are not listed |

`number` is exact, so `0.1 + 0.2` is `0.3`. The export keeps it as an exact
decimal number, never as a floating-point number.

### Variants

Some values have one of a small number of shapes. `oneOf` lists the shapes,
and each value matches exactly one of them. When the shapes are objects,
each shape SHOULD have a part with a fixed value, so that a reader, a
constraint and a derivative can see which shape a value has
([FD8](#field-rules)). Constraints and derivatives read a part with the
[`part` key](constraint.md#filter-and-unless).

A choice between sorts of things, such as a pager or a chat channel, is not a
field. It is a [union of kinds](#unions).

### Field rules

- **FD1.** A field MUST use only the keywords in the table above.
- **FD2.** `required`, `$ref`, `null`, `anyOf`, `allOf`, `not`,
  `if`, `then`, `else` and `additionalProperties` MUST NOT appear. The error
  tells what to write instead.
- **FD3.** A field is required, unless it has `optional: true` or a
  `default`. A field SHOULD NOT have both, because a default already makes
  the field optional.
- **FD4.** `pattern` MUST be a valid regular expression. `format` MUST be
  `date`, `date-time` or `duration` (ISO 8601), or `uri`: an absolute URI
  (Uniform Resource Identifier, RFC 3986), with a scheme such as `https:`.
- **FD5.** The rest of the field's schema MUST allow each value in `enum`,
  the `default` and the `const`.
- **FD6.** There is no null. A field with no value is omitted, and never has
  the value `null`.
- **FD7.** Each choice in `oneOf` MUST be a schema that uses the keywords
  above, but not `optional` or `default`. A value MUST match exactly one
  choice.
- **FD8.** When the choices of a `oneOf` are objects, each choice SHOULD have
  a part with the same name and a different `const` value.
- **FD9.** `enum` MUST be a list of one or more values that are all text
  or all numbers.

## Value types

A value type gives a name to a schema one time, so that many fields can use
the schema again. A value type can hold a `oneOf`. Then all the fields that
name it share the same variants. A value type is a statement like all other statements, and
is imported in the same way:

```yaml
# defs/names.of.yaml
Name:
  is: ValueType
  tags: [privacy, backups]
  definition: A lowercase identifier for services, tables, data classes and regions.
  type: string
  pattern: "^[a-z][a-z0-9_]*$"
  maxLength: 63
  examples: [payments, eu_west]
  notExamples: [Payments, 2fa, eu-west]

Seconds:
  is: ValueType
  tags: [privacy]
  definition: A number of seconds that a service waits for an answer.
  type: integer
  minimum: 1
  maximum: 3600

URL:
  is: ValueType
  tags: [privacy]
  definition: The address of a page on the web.
  type: string
  format: uri

Percent:
  is: ValueType
  tags: [privacy]
  definition: A share of a whole, in parts of one hundred.
  type: number
  minimum: 0
```

```yaml
# defs/service.of.yaml
import:
  - from: file:names.of.yaml
    use: [Name, Seconds, Percent, URL]
```

| Key | Required | Value |
|---|---|---|
| `is` | yes | `ValueType` |
| `definition` | yes | one sentence that tells what the value holds; product's pages show it |
| `tags` | no | the [tags](tag.md) that the value type belongs to |
| `examples` | no | a list of values that the value type allows |
| `notExamples` | no | a list of values that the value type does not allow |
| any keyword above, but not `optional` | — | the schema |

The `examples` and `notExamples` of a value type are values, not text as on a
kind. The tool checks each one against the schema, so they show what the
schema means and test it too. `Name` above allows `eu_west`, but not
`eu-west`.

- **VT1.** A value type MUST have a `definition`.
- **VT2.** A value type MUST NOT use the name of a built-in type (`string`,
  `integer`, `number`, `boolean`, `array`, `object`). Built-in types do not
  need an import.
- **VT3.** A field that names a value type MAY narrow it, but MUST NOT widen
  it. For example, `type: Name` with `maxLength: 30` is allowed, but with
  `maxLength: 100` it is an error. This rule also applies to `minLength`,
  `minimum`, `maximum` and `format`.
- **VT4.** The language checks a value against the value type and against
  the field's own keywords. The value must satisfy both.
- **VT5.** A value type is a type of its own, not only a narrower schema. Two
  fields have the same type only if one of these conditions is true:
  - Both fields name the same value type.
  - Neither field names a value type, and both fields have the same built-in
    type.

  `Seconds` and a plain `integer` are different types. A field that
  narrows a value type ([VT3](#value-types)) keeps that value type.
- **VT6.** A field that names a value type with `oneOf` MUST NOT add
  keywords to it, other than `optional` and `default`.
- **VT7.** `examples` of a value type MUST be a list of one or more values,
  and the value type MUST allow each of them.
- **VT8.** `notExamples` of a value type MUST be a list of one or more
  values, and the value type MUST NOT allow any of them. When the type of the
  value type is `string`, each of them MUST be text: YAML reads `1.0` as a
  number, so write `"1.0"`.
