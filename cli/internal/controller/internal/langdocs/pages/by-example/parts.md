---
title: Parts — The OpenFjord modeling language by example
---

# Parts

> Part of [the language by example](README.md).

A condition on an `object` field names one part of the value with `part`.

<table>
<tr>
<td>

The field `runtime` is an object with two parts. Each service must have a
`language`. The `version` is optional.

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
    runtime:
      type: object
      properties:
        language: { type: string }
        version:  { type: string, optional: true }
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

A test holds a service that is written in Go.

</td>
<td>

```yaml
# tests/matches/checkout-and-orders-are-written-in-go.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service]

checkoutAndOrdersAreWrittenInGo:
  is: Test
  says: The checkout service and the orders service are written in Go.
  facts:
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
        runtime:
          language: go
          version: "1.24"
```

</td>
</tr>
<tr>
<td>

The orders service is written in Go too, and the search service in Python.

</td>
<td>

```yaml
    - name: service/orders
      kind: Service
      fields:
        name: orders
        runtime:
          language: go
    - name: service/search
      kind: Service
      fields:
        name: search
        runtime:
          language: python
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

`part` goes next to `field`. The condition compares the `language` part of
`runtime`, not the whole object. For a part in a part, `part` is a list of
the names.

</td>
<td>

```yaml
        filter:
          - node: $service
            field: runtime
            part: language
            equals:
              value: go
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find: the two services that are
written in Go.

</td>
<td>

```yaml
        are:
          - $service: service/checkout
          - $service: service/orders
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test parts
✓ checkoutAndOrdersAreWrittenInGo   matched as expected
1 passed, 0 failed
```

More about this: [filter and
unless](../../language/reference/constraint.md#filter-and-unless),
[fields](../../language/reference/kind.md#fields).
