---
title: Count — The OpenFjord modeling language by example
---

# Count

> Part of [the language by example](README.md).

`count` holds a nested block, and compares the number of its matches with a
number.

<table>
<tr>
<td>

The package has services.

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
```

</td>
</tr>
<tr>
<td>

A service depends on other services.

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

A test states four services. The checkout service depends on three
services, and the orders service depends on two.

</td>
<td>

```yaml
# tests/matches/only-checkout-depends-on-more-than-two-services.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service, dependsOn]

onlyCheckoutDependsOnMoreThanTwoServices:
  is: Test
  says: Only the checkout service depends on more than two services.
  facts:
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
      links:
        dependsOn: [service/orders, service/search, service/database]
    - name: service/orders
      kind: Service
      fields:
        name: orders
      links:
        dependsOn: [service/search, service/database]
```

</td>
</tr>
<tr>
<td>

The search service and the database depend on nothing.

</td>
<td>

```yaml
    - name: service/search
      kind: Service
      fields:
        name: search
    - name: service/database
      kind: Service
      fields:
        name: database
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

The nested block runs one time for each service. It has one match for each
service that `$service` depends on.

</td>
<td>

```yaml
        filter:
          - count:
              match:
                - link: dependsOn
                  from: $service
                  to:   Service
```

</td>
</tr>
<tr>
<td>

The comparison word goes next to `count`. It takes `value:` with a whole
number. The condition holds when the number of matches is above 2.

</td>
<td>

```yaml
            is above:
              value: 2
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find: only the checkout service.
The count for the orders service is 2.

</td>
<td>

```yaml
        are:
          - $service: service/checkout
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test count
✓ onlyCheckoutDependsOnMoreThanTwoServices   matched as expected
1 passed, 0 failed
```

More about this: [matches](../../language/reference/test.md#matches),
[filter and
unless](../../language/reference/constraint.md#filter-and-unless).
