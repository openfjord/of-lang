---
title: Actions — The OpenFjord modeling language
---

# Actions

> Part of [the reference](../README.md#reference).

An action is something that somebody can do to a thing of the product: create
a service, retire a service, restore a backup. An [actor](actor.md) is who can
do it: a person in a role, an agent, or a program that has an account of its
own.

An action is a definition, next to the kinds: it tells what the action works
on, what the actor who does it gives, and which actors can do it. An action
only declares. The tool checks that the declaration is correct, but it does
not run the action and does not change facts.

## Actions

An action is a statement in `defs/`, with `is: Action`:

<!-- snippet: skip, it imports actors, which the platform example does not have; the by-example page on actions checks a package with actions -->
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
  target: Service
  takes: [name, repository, ownedBy]
  actors: [Engineer]

retireService:
  is: Action
  definition: Stops a service for good, so that no team runs it any more.
  target: Service
  actors: [Engineer, DeployAgent]
```

Read it as follows. An engineer can create a service, and gives its name,
its repository and the team that owns it. An engineer or a deploy agent can
retire a service, and gives nothing more.

| Key | Required | Value |
|---|---|---|
| `is` | yes | `Action` |
| `definition` | yes | one sentence that tells what the action does |
| `target` | yes | the kind of the thing that the action works on |
| `takes` | no | the fields and links of that thing that the actor who does the action gives |
| `actors` | yes | the [actors](actor.md) that can do the action |
| `examples` | no | a list of times that somebody does the action, in words |
| `notExamples` | no | a list of things that look like the action, but are not |
| `tags` | no | the [tags](tag.md) that the action belongs to |
| `docs` | no | the names of the sections of [docs](package.md#docs) that tell more about the action |

The name of an action is a verb phrase in lowerCamelCase, of two words or
more: `createService`, `retireService`, `restoreBackup`.

An action tells who can do what. It does not tell what is true before or
after the action. A rule that must hold, such as "a retired service has no
team that depends on it", is a [constraint](constraint.md) on the facts, as
before.

### Action rules

- **AC1.** An action MUST have a `definition`.
- **AC2.** `target` MUST name one kind that the file defines or imports. It
  MAY be a union. It MUST NOT be an actor ([AT3](actor.md#actor-rules)).
- **AC3.** Each name in `takes` MUST be a field or a link that a thing of
  the `target` kind can have: a field of the kind or of a kind that it
  extends, a link that starts there, or an inverse name of a link that ends
  there ([links of a thing](kind.md#links-of-a-thing)). The file MUST import
  each link and each inverse name. A name MUST NOT occur two times.
- **AC4.** An action MUST have `actors`, with one actor or more. An action
  that no actor can do is an error.
- **AC5.** Each name in `actors` MUST be an [actor](actor.md) that the file
  defines or imports. A kind or a union is not an actor. A name MUST NOT
  occur two times.
- **AC6.** An action MUST be a statement in `defs/`. A fact never names an
  action.
- **AC7.** The name of an action MUST be lowerCamelCase, with two words or
  more.
- **AC8.** An action is internal to its package. `exports` does not list
  it, and a different package cannot import it.
- **AC9.** Each name in `docs` MUST be a [doc](package.md#docs) of the same
  package: the name of a section of a doc
  ([the names of a doc](package.md#the-names-of-a-doc)).
