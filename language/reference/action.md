---
title: Actions and identities — The OpenFjord modeling language
---

# Actions and identities

> Part of [the reference](../README.md#reference).

> **Not built yet.** The tool does not read actions and does not know the
> kind `Identity` yet. This page tells what the language will accept, so that
> the design can be judged before it is built.

An action is something that somebody can do to a thing of the product: create
a service, retire a service, restore a backup. An identity is who can do it:
a person, an agent, or a program that has an account of its own.

The language keeps the two apart. An identity is a [kind](kind.md), and its
things are facts like all other facts. An action is a definition, next to
the kinds: it tells what the action works on, what the person who does it
gives, and which identities can do it. An action only declares. The tool
checks that the declaration is correct, but it does not run the action and
does not change facts.

## Identities

`Identity` is a kind that the language gives. A kind of the package is an
identity when it extends `Identity`, directly or through other kinds:

<!-- snippet: skip, the tool does not know Identity yet, so the platform example does not have this file -->
```yaml
# defs/people.of.yaml
Engineer:
  is: Kind
  extends: Identity
  definition: A person who builds and runs services, and who signs in with an account of their own.
  fields:
    name:
      type: Name

DeployAgent:
  is: Kind
  extends: Identity
  definition: A program that changes services for a team, with an account that the team owns.
  fields:
    name:
      type: Name
  links:
    actsForTeam: exactly 1

actsForTeam:
  is: Link
  from: DeployAgent
  to: Team
  reads: "{from} acts for {to}"
  definition: The team that owns the account of the agent, and answers for what it does.
```

`Identity` has no fields and no links. Each kind that extends it adds the
fields and links that its things need, as each narrower kind does
([KD3](kind.md#kind-rules)).

Because `Identity` is a kind, a rule can match it. The rule then applies to
each thing of each identity kind, also to identity kinds that a package adds
later:

<!-- snippet: skip, the tool does not know Identity yet, so the platform example does not have this rule -->
```yaml
# defs/people.of.yaml
identityHasAName:
  is: Rule
  type: constraint
  says: Each identity must have a name, so that a person can see who did an action.
  match:
    - kind: { name: Identity, as: $who }
  filter:
    - node: $who
      field: name
      is not set: true
  message: "{$who} must have a name."
```

A kind is an identity only when it extends `Identity`. The tool does not
find identities by their names, their fields or their links. Thus, a kind
`Person` that does not extend `Identity` is not an identity, also when each
of its things is a person.

- **ID1.** `Identity` is a kind of the language. A file uses it with no
  import, as a built-in type ([VT2](kind.md#value-types)). A package MUST
  NOT have a statement with the name `Identity`, also when case is ignored.
- **ID2.** A kind is an identity only when it extends `Identity`, directly
  or through other kinds. Nothing else makes a kind an identity.
- **ID3.** A fact MUST NOT name `Identity` as its `kind`, and a derivative
  MUST NOT name it in `becomes`. They name a kind that extends it.
- **ID4.** A union MUST NOT list `Identity`. A union MAY list identity
  kinds. A union is not an identity, because it does not extend
  `Identity` ([KD12](kind.md#unions)), but `by` accepts a union whose listed
  kinds are all identities ([AC5](#action-rules)).

## Actions

An action is a statement in `defs/`, with `is: Action`:

<!-- snippet: skip, the tool does not read actions yet, so the platform example does not have this file -->
```yaml
# defs/service-actions.of.yaml
import:
  - from: file:service.of.yaml
    use: [Service, ownedBy]
  - from: file:people.of.yaml
    use: [Engineer, DeployAgent]

createService:
  is: Action
  definition: Adds a service, with its name, its code and the team that owns it.
  actsOn: Service
  takes: [name, repository, ownedBy]
  by: [Engineer]

retireService:
  is: Action
  definition: Stops a service for good, so that no team runs it any more.
  actsOn: Service
  takes: [status]
  by: [Engineer, DeployAgent]
```

Read it as follows. An engineer can create a service, and gives its name,
its repository and the team that owns it. An engineer or a deploy agent can
retire a service, and gives its status.

| Key | Required | Value |
|---|---|---|
| `is` | yes | `Action` |
| `definition` | yes | one sentence that tells what the action does |
| `actsOn` | yes | the kind of the thing that the action works on |
| `takes` | no | the fields and links of that thing that the person who does the action gives |
| `by` | yes | the identity kinds whose things can do the action |
| `examples` | no | a list of times that somebody does the action, in words |
| `notExamples` | no | a list of things that look like the action, but are not |
| `tags` | no | the [tags](tag.md) that the action belongs to |
| `docs` | no | the [docs](package.md#docs) that tell more about the action |

The name of an action is a verb phrase in lowerCamelCase, of two words or
more: `createService`, `retireService`, `restoreBackup`.

An action tells who can do what. It does not tell what is true before or
after the action. A rule that must hold, such as "a retired service has no
team that depends on it", is a [constraint](constraint.md) on the facts, as
before.

### Action rules

- **AC1.** An action MUST have a `definition`.
- **AC2.** `actsOn` MUST name one kind that the file defines or imports. It
  MAY be a union.
- **AC3.** Each name in `takes` MUST be a field or a link that a thing of
  the `actsOn` kind can have: a field of the kind or of a kind that it
  extends, a link that starts there, or an inverse name of a link that ends
  there ([links of a thing](kind.md#links-of-a-thing)). The file MUST import
  each link and each inverse name. A name MUST NOT occur two times.
- **AC4.** An action MUST have `by`, with one or more kinds. An action that
  no identity can do is an error.
- **AC5.** Each kind in `by` MUST be an identity ([ID2](#identities)), or a
  union whose listed kinds are all identities. The file MUST define or
  import each kind. A kind MUST NOT occur two times.
- **AC6.** An action MUST be a statement in `defs/`. A fact never names an
  action.
- **AC7.** The name of an action MUST be lowerCamelCase, with two words or
  more.
- **AC8.** An action is internal to its package. `exports` does not list
  it, and a different package cannot import it.
