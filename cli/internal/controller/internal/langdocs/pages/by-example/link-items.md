---
title: Link items — The OpenFjord modeling language by example
---

# Link items

> Part of [the language by example](README.md).

A link item in `match` is one link that must exist between two things.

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

A test tells who owns which service. It holds its facts: two teams and
two services. The payments team owns the checkout service. The search
service has no owner.

</td>
<td>

```yaml
# tests/matches/payments-owns-checkout.of.yaml
import:
  - from: file:../../defs/product.of.yaml
    use: [Service, Team, ownedBy]

paymentsOwnsCheckout:
  is: Test
  says: The payments team owns the checkout service.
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
    - name: service/search
      kind: Service
      fields:
        name: search
```

</td>
</tr>
<tr>
<td>

The pattern under `matches` has a kind item for each variable.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Service, as: $service }
          - kind: { name: Team, as: $team }
```

</td>
</tr>
<tr>
<td>

The link item has `link`, `from` and `to`. `match` finds each combination of
a service and a team for which the `ownedBy` link exists.

</td>
<td>

```yaml
          - link: ownedBy
            from: $service
            to:   $team
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find. There is one row: the
checkout service and the payments team. The search service and the
discovery team have no such link, so they are not in a row.

</td>
<td>

```yaml
        are:
          - { $service: service/checkout, $team: team/payments }
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test link-items
✓ paymentsOwnsCheckout   matched as expected
1 passed, 0 failed
```

More about this: [expect matches](../../language/reference/test.md#matches),
[match](../../language/reference/constraint.md#match).
