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

## An actor or a kind

People can be in a package in two ways. To choose, ask one question: do
they act directly on the things in the package?

- If they do, they MUST be modeled as an actor, never only as a kind.
  The actions that they do name them in `actors`. An engineer who retires
  a service is an actor of a package of services. When the package also
  keeps facts about them, they have a kind as well, for their record
  ([people who act and have a record](#people-who-act-and-have-a-record)).
- If they do not, and the package only describes them, they are a
  [kind](kind.md). The package holds facts about them, as it does about
  any other thing.

Some people act through another person. In a library, a member does not
lend a book: the member asks, and a librarian records the loan. The
librarian is the actor of the action that lends the book, and the member
is a kind, whose loans the package records. Look at who does the action,
not at who wants it.

The same people can be an actor in one package and a kind in another.

### People who act and have a record

Often the people who act are also people the package keeps facts about. A
shopper places orders directly, so the shopper is an actor. The shop also
records the address of the shopper and the orders that the shopper placed.
An actor has no fields, and no fact links to it (AT3, AT4), so the record
is a kind. Model the two apart, and connect them with a link of the actor:

<!-- snippet: skip, the platform example has no actors -->
```yaml
# defs/shop.of.yaml
Shopper:                       # who acts
  is: Actor
  links:
    signsInAs: exactly 1

Customer:                      # the record of the person
  is: Kind
  definition: The record that the shop keeps of a person who buys from it.
  fields:
    name:    { type: string }
    address: { type: string }

signsInAs:
  is: Link
  from: Shopper
  to: Customer
  reads: "{from} signs in as {to}"
  definition: The record of the person who uses the shop. The shop gives each shopper exactly one.

placeOrder:
  is: Action
  definition: Asks the shop to sell one or more products.
  target: Order
  actors: [Shopper]            # the actor does the action
```

The actor does the actions. The kind holds the facts: the fields of the
person, and the links of other things to the person, such as the customer
who placed an order. The link of the actor says whose record the kind is.
Never name the kind in `actors`, and never give the actor the facts of the
record.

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
