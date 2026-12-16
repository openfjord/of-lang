---
title: Kind items — The OpenFjord modeling language by example
---

# Kind items

> Part of [the language by example](README.md).

A kind item in `match` gives a variable to the things of a kind.

<table>
<tr>
<td>

The package has two kinds. The first kind is `Service`.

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
```

</td>
</tr>
<tr>
<td>

The second kind is `Team`.

</td>
<td>

```yaml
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

A link connects the two kinds: a team owns each service. A kind that nothing
refers to is an error ([connected
definitions](../../language/reference/package.md#connected-definitions)).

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

A test states two services and one team.

</td>
<td>

```yaml
# tests/matches/checkout-and-search-are-services.of.yaml
import:
  - from: file:../../defs/product.of.yaml
    use: [Service, Team]

checkoutAndSearchAreServices:
  is: Test
  says: The facts hold two services and a team. The services are checkout and search.
  facts:
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
    - name: service/search
      kind: Service
      fields:
        name: search
    - name: team/payments
      kind: Team
      fields:
        name: payments
```

</td>
</tr>
<tr>
<td>

The pattern under `matches` has a kind item. The kind item names the kind
`Service` and gives it the variable `$service`. The variable represents each
service in turn. Each variable has exactly one kind item.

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

`are` lists the rows that the pattern must find: the two services. The team
is not a service, so `$service` never represents it.

</td>
<td>

```yaml
        are:
          - $service: service/checkout
          - $service: service/search
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test kind-items
✓ checkoutAndSearchAreServices   matched as expected
1 passed, 0 failed
```

More about this: [matches](../../language/reference/test.md#matches),
[match](../../language/reference/constraint.md#match).
