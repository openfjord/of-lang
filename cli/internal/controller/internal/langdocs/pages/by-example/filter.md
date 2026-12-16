---
title: Filter — The OpenFjord modeling language by example
---

# Filter

> Part of [the language by example](README.md).

`filter` holds conditions. It keeps the matches for which each condition
holds.

<table>
<tr>
<td>

Each service has a name and a number of replicas. A replica is one copy of
the service that runs.

</td>
<td>

```yaml
# defs/service.of.yaml
Service:
  is: Kind
  definition: A program that runs in production and answers requests.
  fields:
    name:
      type: string
    replicas:
      type: integer
```

</td>
</tr>
<tr>
<td>

A link connects `Service` to the rest of the package: a service depends on
the services that it calls. A kind that nothing refers to is an error
([connected
definitions](../../language/reference/package.md#connected-definitions)).

</td>
<td>

```yaml
dependsOn:
  is: Link
  from: Service
  to: Service
  reads: "{from} depends on {to}"
  definition: The first service calls the second service to do its work.
```

</td>
</tr>
<tr>
<td>

A test states three services with different numbers of replicas.

</td>
<td>

```yaml
# tests/matches/orders-and-checkout-have-from-2-to-11-replicas.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service]

ordersAndCheckoutHaveFrom2To11Replicas:
  is: Test
  says: The orders service and the checkout service have 2 or more replicas, but fewer than 12.
  facts:
    - name: service/orders
      kind: Service
      fields:
        name: orders
        replicas: 2
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
        replicas: 4
    - name: service/search
      kind: Service
      fields:
        name: search
        replicas: 12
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

A condition names a `node` and a `field`. Then it gives a comparison word,
and `value:` with a literal to compare with. `is at least` holds when the
service has 2 or more replicas.

</td>
<td>

```yaml
        filter:
          - node: $service
            field: replicas
            is at least:
              value: 2
```

</td>
</tr>
<tr>
<td>

`is below` holds when the service has fewer than 12 replicas. The other
comparison words that take `value:` are `equals`, `does not equal`, `is
above` and `is at most`.

</td>
<td>

```yaml
          - node: $service
            field: replicas
            is below:
              value: 12
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find. The two conditions hold for
the orders service and the checkout service. The search service has 12
replicas, so the second condition does not hold for it.

</td>
<td>

```yaml
        are:
          - $service: service/orders
          - $service: service/checkout
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test filter
✓ ordersAndCheckoutHaveFrom2To11Replicas   matched as expected
1 passed, 0 failed
```

More about this: [matches](../../language/reference/test.md#matches),
[filter and
unless](../../language/reference/constraint.md#filter-and-unless).
