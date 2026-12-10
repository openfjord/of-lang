---
title: Actors — The OpenFjord modeling language
---

# Actors

> Part of [the reference](../README.md#reference).

An actor is who can do an [action](action.md): a person in a role, an agent,
or a program that has an account of its own. An actor is a statement in
`defs/`, with `is: Actor`:

<!-- snippet: skip, the platform example has no actors; the by-example page on actions checks a package with actors -->
```yaml
# defs/people.of.yaml
import:
  - from: pkg:@acme/org
    use: [Team]

Engineer:
  is: Actor
  links:
    memberOfTeam: at least 1

DeployAgent:
  is: Actor
  links:
    actsForTeam: exactly 1

memberOfTeam:
  is: Link
  from: Engineer
  to: Team
  reads: "{from} is a member of {to}"
  definition: A team that the engineer builds and runs services with.

actsForTeam:
  is: Link
  from: DeployAgent
  to: Team
  reads: "{from} acts for {to}"
  definition: The team that owns the account of the agent, and answers for what it does.
```

Read it as follows. An engineer is a member of one team or more. A deploy
agent acts for exactly one team.

| Key | Required | Value |
|---|---|---|
| `is` | yes | `Actor` |
| `links` | yes | how many of each link the actor has, as in a [kind](kind.md#links-of-a-thing) |

The name of an actor is the key of its statement, in UpperCamelCase:
`Engineer`, `DeployAgent`, `Librarian`.

An actor is not a kind. It has no things: no fact is an engineer, and no fact
links to one. An actor has no fields and no definition, and nothing extends
it. Its links tell where the actor stands in the product: the team of an
engineer, the team that an agent acts for. They are declarations only. The
tool checks that each one is correct, but no fact uses them.

## Actor rules

- **AT1.** An actor MUST be a statement in `defs/`.
- **AT2.** An actor MUST have `links`, with one count or more. Each name
  under `links` MUST be a link that starts at the actor, or an inverse name
  of a link that ends at the actor. The file MUST define or import each one.
  An actor MUST NOT name the same link two times. Each count MUST be one
  that [KD16](kind.md#links-of-a-thing) allows.
- **AT3.** An actor is not a kind. A kind MUST NOT name an actor in
  `extends` or `oneOf`. A fact MUST NOT name an actor as its `kind`, and a
  derivative MUST NOT name one in `becomes`. A rule MUST NOT name an actor
  in a kind item. An action MUST NOT name an actor as its `target`.
- **AT4.** No fact links to an actor. A fact, a rule and a test MUST NOT use
  a link that starts or ends at an actor. A kind MUST NOT give a count for
  such a link.
- **AT5.** An actor is internal to its package unless `actors` in
  `exports` lists it. A different package MAY import an exported actor and
  name it in the `actors` of its own actions. A link that starts or ends at
  an actor is exported in `links`, like any link, and AT4 holds for it in
  every package.
