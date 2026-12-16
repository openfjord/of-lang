---
title: Same as — The OpenFjord modeling language by example
---

# Same as

> Part of [the language by example](README.md).

`same as:` compares with a variable, or with a field of a variable, in place
of a literal.

<table>
<tr>
<td>

Each service has a name and a port.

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
    port:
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

A test holds three services. Two of them have the same port.

</td>
<td>

```yaml
# tests/matches/checkout-and-orders-share-a-port.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service]

checkoutAndOrdersShareAPort:
  is: Test
  says: The checkout service and the orders service have the same port.
  facts:
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
        port: 8080
    - name: service/orders
      kind: Service
      fields:
        name: orders
        port: 8080
    - name: service/search
      kind: Service
      fields:
        name: search
        port: 9090
```

</td>
</tr>
<tr>
<td>

The pattern under `matches` finds the services that have the same port as
another service. It has two variables for services. `match` finds each
combination of two services.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Service, as: $service }
          - kind: { name: Service, as: $other }
```

</td>
</tr>
<tr>
<td>

Two variables can represent the same thing. This condition prevents it:
`same as:` with a variable compares the two things.

</td>
<td>

```yaml
        filter:
          - node: $service
            does not equal:
              same as: $other
```

</td>
</tr>
<tr>
<td>

`same as:` with a `node` and a `field` compares with the value of that
field. The condition holds when the two ports are equal.

</td>
<td>

```yaml
          - node: $service
            field: port
            equals:
              same as:
                node: $other
                field: port
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find. The checkout service and
the orders service have the same port, so there is a row for each order of
the two. No other service has the port of the search service.

</td>
<td>

```yaml
        are:
          - { $service: service/checkout, $other: service/orders }
          - { $service: service/orders, $other: service/checkout }
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test same-as
✓ checkoutAndOrdersShareAPort   matched as expected
1 passed, 0 failed
```

More about this: [expect matches](../../language/reference/test.md#matches),
[filter and
unless](../../language/reference/constraint.md#filter-and-unless).
