---
title: A kind alone — The OpenFjord modeling language by example
---

# A kind alone

> Part of [the language by example](README.md).

An end of a link item can be a kind alone, without a variable. This is for a
thing that nothing else refers to.

<table>
<tr>
<td>

The package has services and teams.

</td>
<td>

```yaml
# defs/product.of.yaml
Service:
  is: Kind
  definition: A program that runs in production and answers requests.
  fields:
    name:
      type: string

Team:
  is: Kind
  definition: A group of people who build and run services.
  fields:
    name:
      type: string
```

</td>
</tr>
<tr>
<td>

The link `ownedBy` goes from a service to a team.

</td>
<td>

```yaml
ownedBy:
  is: Link
  from: Service
  to: Team
  reads: "{from} is owned by {to}"
  definition: The team that builds and runs the service.
```

</td>
</tr>
<tr>
<td>

A test states two teams and one service. The payments team owns the service.

</td>
<td>

```yaml
# tests/matches/only-payments-owns-a-service.of.yaml
import:
  - from: file:../../defs/product.of.yaml
    use: [Service, Team, ownedBy]

onlyPaymentsOwnsAService:
  is: Test
  says: Only the payments team owns a service.
  facts:
    - name: team/payments
      kind: Team
      fields:
        name: payments
    - name: team/discovery
      kind: Team
      fields:
        name: discovery
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
      links:
        ownedBy: team/payments
```

</td>
</tr>
<tr>
<td>

The pattern under `matches` finds the teams that own a service. The teams
have the variable `$team`.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Team, as: $team }
```

</td>
</tr>
<tr>
<td>

The pattern does not refer to the service again, so the `from` end gives
the kind alone. This end only has to exist. A variable that only one link
end uses is an error.

</td>
<td>

```yaml
          - link: ownedBy
            from: Service
            to:   $team
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find: the payments team. No
service has a link to the discovery team.

</td>
<td>

```yaml
        are:
          - $team: team/payments
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test kind-alone
✓ onlyPaymentsOwnsAService   matched as expected
1 passed, 0 failed
```

More about this: [matches](../../language/reference/test.md#matches),
[match](../../language/reference/constraint.md#match).
