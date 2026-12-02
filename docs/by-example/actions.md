---
title: Actions and identities — The OpenFjord modeling language by example
---

# Actions and identities

> Part of [the language by example](README.md).

An action is something that somebody can do to a thing. An identity is who can do it.

<table>
<tr>
<td>

`Identity` is a kind that the language gives, with no import. A kind whose things can do actions extends it. An engineer is a person with an account of their own.

</td>
<td>

```yaml
# defs/people.of.yaml
Engineer:
  is: Kind
  extends: Identity
  definition: A person who builds and runs services, with an account of their own.
  fields:
    name:
      type: string
```

</td>
</tr>
<tr>
<td>

A deploy agent is a program, and also an identity. A kind is an identity only when it extends `Identity`: the tool never guesses it from a name.

</td>
<td>

```yaml
DeployAgent:
  is: Kind
  extends: Identity
  definition: A program that changes services for a team, with an account that the team owns.
  fields:
    name:
      type: string
```

</td>
</tr>
<tr>
<td>

A union of identity kinds gives one name to the identities that can do the same actions.

</td>
<td>

```yaml
Operator:
  is: Kind
  definition: An engineer or a deploy agent, who can change a running service.
  oneOf: [Engineer, DeployAgent]
```

</td>
</tr>
<tr>
<td>

An action works on a kind of the package.

</td>
<td>

```yaml
# defs/service.of.yaml
import:
  - from: file:people.of.yaml
    use: [Engineer, Operator]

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

`is: Action` declares what somebody can do. `actsOn` names the kind, `takes` the fields and links that the person who does it gives, and `by` the identities that can do it. Each action has `by`, and each kind in it is an identity, or a union of identities.

</td>
<td>

```yaml
createService:
  is: Action
  definition: Adds a service with its name.
  actsOn: Service
  takes: [name]
  by: [Engineer]

retireService:
  is: Action
  definition: Stops a service for good, so that nobody runs it any more.
  actsOn: Service
  takes: [status]
  by: [Operator]
```

</td>
</tr>
<tr>
<td>

A test of terms shows which kinds are identities.

</td>
<td>

```yaml
# tests/terms/identities.of.yaml
import:
  - from: file:../../defs/people.of.yaml
    use: [Engineer, DeployAgent]

engineersAndAgentsAreIdentities:
  is: Test
  says: An engineer and a deploy agent are identities. An identity is not always an engineer.
  expect:
    derived:
      - kind: Engineer
        is a: Identity
      - kind: DeployAgent
        is a: Identity
    notDerived:
      - kind: Identity
        is a: Engineer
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
  acts on:  Service
  takes:    status
  by:       Operator
```

More about this: [actions and identities](../../language/reference/action.md).
