---
title: Constraint rules — The OpenFjord modeling language
---

# Constraint rules

> Part of [the reference](../README.md#reference).

A rule is a definition with `is: Rule`. Its `type` tells what it does with
each match: a rule with `type: constraint` rejects facts, and a rule with
`type: derivative` adds facts ([derivative rules](derivative.md)). This
page is about constraint rules, which it also calls constraints.

A constraint rejects facts. It finds things and the links between them, and
it uses conditions to narrow the matches. It reports each match as a
violation. A match that satisfies the conditions under `unless` is not a
violation. A constraint with no `match` looks at all the facts at once
([with no match](#with-no-match)).

## With `unless`

```yaml
# defs/privacy.of.yaml
publicServiceDeclaresItsData:
  is: Rule
  type: constraint
  tags: [privacy]
  says: >
    The privacy notice must name each data class that an active public
    service handles.
  match:
    - kind: { name: PublicService, as: $service }
    - kind: { name: DataClass, as: $data }
    - link: handlesData
      from: $service
      to:   $data
  filter:
    - node:  $service
      field: status
      equals:
        value: active
  unless:
    - at least one:
        match:
          - link: declaresData
            from: $service
            to:   $data
  message: "The privacy notice must tell that {$service} handles {$data}."
```

Read it as follows. A public service handles a data class. When the service
is active, this is a violation, unless the privacy notice names the data
class next to the service.

## Without `unless`

```yaml
# defs/service.of.yaml
noCallLoop:
  is: Rule
  type: constraint
  says: A service must not depend on itself, directly or through other services.
  match:
    - kind: { name: Service, as: $service }
    - link: dependsOn
      from: $service
      to:   $service
  message: "{$service} must not depend on itself."
```

Each match is a violation. The link `dependsOn` chains, so this constraint
also finds a service that depends on itself through other services.

## With no match

A constraint can leave out `match`. Then it has no variables, and it looks
at all the facts at once: its `filter` holds or does not hold for the
facts as a whole. The tool checks it one time. When each condition of the
`filter` holds, the facts break the constraint one time. Use it for a fact
that must exist, such as one library with its default language:

<!-- snippet: skip, a rule with no match applies to every test of the platform example, so the package does not have this one; the by-example page "Constraints with no match" shows it in a package -->
```yaml
# defs/library.of.yaml
oneLibrary:
  is: Rule
  type: constraint
  says: Exactly one library must be defined.
  filter:
    - count:
        match:
          - kind: { name: Library }
      does not equal:
        value: 1
  message: Exactly one library must be defined.
```

The conditions of such a `filter` use nested blocks (`count`, `at least
one`, `none`, and `any of` with these), because there is no variable for a
`node` to name. A nested block with only kind items finds or counts the
things of those kinds, so its kind items need no `as`. The message has no
placeholders: it states the rule.

Each test holds its own facts, and all the constraints run on them. Thus,
a constraint with no match applies to each test with facts. A test with no
facts is about [derived terms](test.md#derived-terms), and the constraints
do not check it.

Four principles apply to constraints:

1. **Readability comes before brevity.** Keys and words state each part
   in full. There are no expression strings to parse.
2. **No implicit variables.** Each variable has a kind item. A constraint
   never reaches a thing through a dotted path. A thing that the constraint
   refers to again has a variable.
3. **Variables start with `$`,** so a reader cannot confuse a variable with a
   kind, a link, a field or a value.
4. **The sentence is plain words.** Product people read `says`, so `says` names no
   variables. Variables are part of the logic.

| Key | Required | Value |
|---|---|---|
| `is` | yes | `Rule` |
| `type` | yes | `constraint` |
| `tags` | no | the [tags](tag.md) of the definition |
| `says` | yes | the rule, in plain words |
| `match` | no | the things and the links to find; with no `match`, the constraint looks at all the facts at once |
| `filter` | no | conditions that narrow the matches |
| `unless` | no | conditions that excuse a match |
| `message` | yes | what a violation says |

## Match

`match` lists the things and the links to find. It has two sorts of item.

```yaml
# defs/service.of.yaml
sharedServiceWritesNoTable:
  is: Rule
  type: constraint
  says: A shared service writes no table, so that it gives the same answer to each service that depends on it.
  match:
    - kind: { name: SharedService, as: $service }
    - kind: { name: Table, as: $table }
    - link: writesTable
      from: $service
      to:   $table
  message: "{$service} must not write {$table}."
```

A kind item names a kind, and gives a variable to the things of that kind,
as in `kind: { name: SharedService, as: $service }`. The variable represents
each thing of that kind in turn. A variable is `$`,
then a lowercase letter, then letters and digits: `$service`, `$called`. Each
variable has exactly one kind item, so its kind is written in one place.
Every other mention of the variable is the variable alone.

A link item is one link that must exist between two things, such as the
`writesTable` link from `$service` to `$table`.

`from` and `to` are each a variable or a kind. A variable is for a thing
that the constraint refers to again. A kind alone is for a thing that nothing
else refers to, as in `from: Service`. A constraint has no unused variables.

`match` finds each combination of things for which all its items hold. Each
combination is one match: a row that gives one thing to each variable. Two
matches that give the same things to the same variables are one match. An
end with a kind alone only has to exist. In a nested block, a row also gives
one thing to each end with a kind alone. Thus `count` counts the different
things there, for example the services that depend on a service in `sharedServiceFromCalls`. Two
variables can represent the same thing, unless a condition prevents it. One
variable at two ends, as in `noCallLoop`, is the same thing at both ends.

The inverse name of a link reads the link in the opposite direction:
`link: ownsService, from: $team, to: $service` matches exactly the same
things as `link: ownedBy, from: $service, to: $team`.

`indirectly: true` matches the link one or more times in a sequence: directly, or through other things. It is `false` when it is omitted, and the link item then matches the link once. The things
between the two ends have no names. Thus a longer chain between the same two
things is still one match. Explanations list the steps.

```yaml
# defs/team.of.yaml
noTeamLoop:
  is: Rule
  type: constraint
  says: A team must not depend on itself, directly or through other teams.
  match:
    - kind: { name: Team, as: $team }
    - link: dependsOnTeam
      from: $team
      to:   $team
      indirectly: true
  message: "{$team} must not depend on itself."
```

`indirectly` is for a link that does not chain. A link with `chains: true`
already holds for each longer chain.

A narrower kind limits the matches. In `sharedServiceWritesNoTable`, the kind
item `SharedService` limits the `writesTable` link items to the tables that
shared services write.

## Filter and unless

`filter` and `unless` both contain conditions, and both receive the matches
one at a time. `filter` selects the matches that the constraint applies to.
`unless` tells which of these matches to excuse. Each condition in a list must
hold. Thus `unless` excuses a match only when all its conditions hold.

A condition applies to a thing (`node` alone) or to one of its fields (`node`
and `field`). Then it gives a comparison word and what to compare with:

- `value:` (a literal)
- `values:` (a list, for `is one of`)
- `same as:` (a variable, or a variable and a field).

```yaml
# defs/service.of.yaml
publicServiceWaitsLongest:
  is: Rule
  type: constraint
  says: A public service waits longer for an answer than each other service that it depends on.
  match:
    - kind: { name: PublicService, as: $service }
    - kind: { name: Service, as: $called }
    - link: dependsOn
      from: $service
      to:   $called
  filter:
    - node: $called
      does not equal:
        same as: $service
    - node:  $called
      field: timeoutSeconds
      is at least:
        same as:
          node:  $service
          field: timeoutSeconds
  unless:
    - node:  $service
      field: status
      is one of:
        values: [retired]
  message: "{$service} must have a longer timeout than {$called}."
```

Read it as follows. A public service depends on another service that waits as long
as the public service or longer. This is a violation, unless the public
service is retired.

| Word | Holds when |
|---|---|
| `equals`, `does not equal` | the two are equal, or are not equal |
| `is above`, `is below` | the first is greater, or smaller |
| `is at least`, `is at most` | the first is greater or equal, or smaller or equal |
| `is one of` | the first equals one of `values` |
| `is a` | the thing has the named kind (`is a: SharedService`) |
| `is set`, `is not set` | the field has a value, or has no value (`is set: true`, `is not set: true`) |

When a condition compares a thing without a field, it compares the id of the
thing. A field with no value fails all comparisons except `is not set`.

A condition on an `object` field can name one of its parts with `part`,
for example `field: schedule, part: timezone`. For a part in a part, `part`
is a list of the names, from the outer part to the inner part. When the
value has no such part, the condition holds only for `is not set`. A
comparison holds only when the value has the type of the other side.

A condition cannot see links directly. It reaches links through a nested
block. A nested block has its own `match` and an optional `filter`. It runs
one time for each match of the constraint:

| Word | Holds when |
|---|---|
| `at least one` | the nested block has one or more matches |
| `none` | the nested block has no matches |
| `count` | the number of its matches satisfies the comparison word next to it |
| `any of` | one or more of the listed conditions hold |

When a rule only tells how many of one link each thing of a kind has, the
kind can state it with a count, and no constraint is necessary
([links of a thing](kind.md#links-of-a-thing)).

There is no general `not`. `does not equal`, `is not set` and `none` cover the
negative cases, and each condition stays easy to read alone.

## Messages

A message states the rule that the match breaks. It SHOULD use the words
"must" or "must not". It quotes variables in braces, and the match gives
their values. `{$service}` gives the id of the thing. `{$service.status}` gives
the value of a field, or the words "not set" when the field has no value.

## Rules

- **CN1.** A constraint MUST have a `says` sentence, and the sentence MUST
  NOT contain a `$` word.
- **CN2.** Every item in `match` MUST be a kind item or a link item. A kind
  item MUST have `kind` with `name` and `as`. `name` MUST be a kind that the
  file defines or imports, and `as` MUST be a variable. A link item MUST have
  `link`, `from` and `to`, and MAY have `indirectly: true`. `link` MUST be a
  link, or an inverse name, that the file defines or imports.
- **CN3.** Each `from` and each `to` MUST be a variable or a kind. A
  variable there MUST have a kind item, in the same `match` or in a
  `match` that encloses its nested block.
- **CN4.** The kind at each end of a link item MUST be the kind that the
  link joins at that end, or a kind that extends it. For a variable, this is
  the kind in its kind item.
- **CN5.** Conditions MUST write a variable alone (`$service`). A message
  MUST write `{$variable}` or `{$variable.field}`. Every variable that they
  use MUST have a kind item.
- **CN6.** A variable belongs to the `match` that has its kind item: the
  constraint's own `match`, or the `match` of a nested block. A variable of a
  nested block MUST NOT be used outside that block, and this includes the message.
- **CN7.** A condition MUST be one of the forms above. `is set` and `is not
  set` MUST name a field, and their value MUST be `true`. `is a` MUST name a kind.
- **CN8.** A comparison MUST compare values of the same type: two fields
  that name the same value type, or two fields that name no value type and
  have the same built-in type. A literal MUST be a value that the field
  allows. A literal that a condition compares with a node without a field
  MUST be the id of a fact.
- **CN9.** A field can occur in a condition, next to `node` or in `same as`.
  A field can also occur in a message. Such a field MUST be a field of that
  variable's kind, or of a kind that it extends.
- **CN10.** When a condition compares two nodes without fields, the two
  variables MUST have the same kind, or kinds where one extends the other.

- **CN12.** A constraint MUST have a `message`. The message SHOULD use the
  words "must" or "must not".
- **CN13.** A constraint MUST NOT have `derive`. Constraints add no facts.
- **CN15.** `part` MAY appear only next to `field`. Each name in `part`
  MUST be a part that the schema of the field defines. For a `oneOf`, one
  or more of the choices MUST define it. The comparison uses the type of
  that part.
- **CN16.** A constraint that has `match` MUST have at least one item in
  it. Each nested block MUST have `match`, with at least one item.
- **CN20.** A constraint with no `match` MUST have `filter`. Its message
  MUST NOT quote a variable, because it has none. The tool checks it one
  time against all the facts, and the facts break it one time when each
  condition of its `filter` holds.
- **CN17.** Each variable MUST have exactly one kind item. Two kind items
  in one constraint MUST NOT give the same variable.
- **CN18.** Each variable MUST be used outside its kind item: at two or
  more places, or in a condition or the message. A variable at one link end and nowhere else
  refers to nothing, so that end gives the kind alone. In a nested block
  with no link items, the kind item alone is the use: the block finds or
  counts the things of that kind, and the kind item MAY leave out `as`.
  Everywhere else a kind item MUST have `as`.
- **CN19.** `count` MUST have one comparison word: `equals`, `does not
  equal`, `is above`, `is below`, `is at least` or `is at most`. Its value
  MUST be `value:` with a whole number, 0 or more.

## How constraints run

Constraints run after all [derivative rules](derivative.md) finish. They run over
stated facts and derived facts, and they add no facts. A link that is not
stated and not derived does not exist. A field with no value is not set, not unknown.

- **CN14.** The tool reports each match that is a violation one time, with
  its message and its explanation. The explanation gives the conditions under
  `unless` that failed, if any, and the facts that the match used.
