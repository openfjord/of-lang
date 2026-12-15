---
title: Actions and actors — The OpenFjord modeling language by example
---

# Actions and actors

> Part of [the language by example](README.md).

An action is something that somebody can do to a thing. An actor is who can do it.

<table>
<tr>
<td>

A kind that the actions work on. A team owns services.

</td>
<td>

```yaml
# defs/people.of.yaml
Team:
  is: Kind
  definition: A group of engineers who build and run services together.
  fields:
    name:
      type: string
```

</td>
</tr>
<tr>
<td>

`is: Actor` declares who can do actions. An actor is not a kind: no fact is an engineer, and an actor has no fields. It has only `links`, with a count for each one, as in a kind.

</td>
<td>

```yaml
Engineer:
  is: Actor
  links:
    memberOfTeam: at least 1
```

</td>
</tr>
<tr>
<td>

A link can start or end at an actor. It tells where the actor stands in the product. No fact uses it.

</td>
<td>

```yaml
memberOfTeam:
  is: Link
  from: Engineer
  to: Team
  reads: "{from} is a member of {to}"
  definition: A team that the engineer builds and runs services with.
```

</td>
</tr>
<tr>
<td>

A deploy agent is a program, and also an actor. It acts for exactly one team.

</td>
<td>

```yaml
DeployAgent:
  is: Actor
  links:
    actsForTeam: exactly 1

actsForTeam:
  is: Link
  from: DeployAgent
  to: Team
  reads: "{from} acts for {to}"
  definition: The team that owns the account of the agent, and answers for what it does.
```

</td>
</tr>
<tr>
<td>

An action works on a kind of the package. A file imports the actors of another file, as any other name.

</td>
<td>

```yaml
# defs/service.of.yaml
import:
  - from: file:people.of.yaml
    use: [Engineer, DeployAgent]

Service:
  is: Kind
  definition: A program that runs in production and answers requests.
  fields:
    name:
      type: string
    status:
      enum: [active, retired]
      default: active
```

</td>
</tr>
<tr>
<td>

`is: Action` declares what somebody can do. `target` names the kind, `takes` the fields and links that the actor who does it gives, and `actors` the actors that can do it. Each action has `actors`, and each name in it is an actor.

</td>
<td>

```yaml
createService:
  is: Action
  definition: Adds a service with its name.
  target: Service
  takes: [name]
  actors: [Engineer]

retireService:
  is: Action
  definition: Stops a service for good, so that nobody runs it any more.
  target: Service
  takes: [status]
  actors: [Engineer, DeployAgent]
```

</td>
</tr>
</table>

An action only declares. The tool checks it, but does not run it and does
not change facts. `explain` tells about one action:

```console
$ of-lang -C actions explain retireService
retireService (Action)
  Stops a service for good, so that nobody runs it any more.
  target:  Service
  takes:   status
  actors:  Engineer, DeployAgent
```

It also tells about one actor:

```console
$ of-lang -C actions explain DeployAgent
DeployAgent (Actor)
  links:
    actsForTeam   exactly 1   a DeployAgent acts for a Team
```

More about this: [actions](../../language/reference/action.md) and
[actors](../../language/reference/actor.md).
