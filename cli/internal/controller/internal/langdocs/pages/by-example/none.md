---
title: None — The OpenFjord modeling language by example
---

# None

> Part of [the language by example](README.md).

`none` holds a nested block, and holds when the block has no matches.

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

A team owns a service.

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

A test holds one team and two services. The payments team owns the
checkout service. The search service states no owner.

</td>
<td>

```yaml
# tests/matches/only-search-has-no-owner.of.yaml
import:
  - from: file:../../defs/product.of.yaml
    use: [Service, Team, ownedBy]

onlySearchHasNoOwner:
  is: Test
  says: Only the search service has no owner.
  facts:
    - name: team/payments
      kind: Team
      fields:
        name: payments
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

The pattern under `matches` finds each service.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Service, as: $service }
```

</td>
</tr>
<tr>
<td>

The nested block runs one time for each service. It finds the teams that own
`$service`. `none` holds when there are no such teams. A nested block can
also have a `filter`.

</td>
<td>

```yaml
        filter:
          - none:
              match:
                - link: ownedBy
                  from: $service
                  to:   Team
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find: the search service only. A
link that is not stated does not exist, so the nested block has no matches
for it.

</td>
<td>

```yaml
        are:
          - $service: service/search
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test none
✓ onlySearchHasNoOwner   matched as expected
1 passed, 0 failed
```

More about this: [expect matches](../../language/reference/test.md#matches),
[filter and
unless](../../language/reference/constraint.md#filter-and-unless).
