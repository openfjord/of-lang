---
title: Objects and arrays — The OpenFjord modeling language by example
---

# Objects and arrays

> Part of [the language by example](README.md).

A field can hold more than one value. An `object` has named parts, and an
`array` is a list of values.

<table>
<tr>
<td>

Each service has a `name`, which is one value.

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

`properties` lists the parts of an `object`, by name. Each part has a
schema, like a field. A part is required, unless it has `optional: true`.

</td>
<td>

```yaml
    onCall:
      type: object
      properties:
        team:
          type: string
        phone:
          type: string
          optional: true
```

</td>
</tr>
<tr>
<td>

`items` gives the schema of each value of an `array`. Here, each value is
a whole number.

</td>
<td>

```yaml
    ports:
      type: array
      items:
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

A test holds two services. The first one gives the two parts of `onCall`,
and a list of two ports.

</td>
<td>

```yaml
# tests/matches/only-checkout-has-payments-on-call.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service]

onlyCheckoutHasPaymentsOnCall:
  is: Test
  says: Only the checkout service has the payments team on call.
  facts:
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
        onCall:
          team: payments
          phone: "+31 20 555 0100"
        ports: [8443, 9090]
```

</td>
</tr>
<tr>
<td>

The second one omits the optional part, and its list has one port.

</td>
<td>

```yaml
    - name: service/search
      kind: Service
      fields:
        name: search
        onCall:
          team: discovery
        ports: [8080]
```

</td>
</tr>
<tr>
<td>

A condition names one part of an `object` field with `part`. The pattern
under `matches` finds the services that have the payments team on call.
`are` lists the rows that the pattern must find: the checkout service only.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Service, as: $service }
        filter:
          - node: $service
            field: onCall
            part: team
            equals:
              value: payments
        are:
          - $service: service/checkout
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test object-fields
✓ onlyCheckoutHasPaymentsOnCall   matched as expected
1 passed, 0 failed
```

More about this: [the keywords of a field](../../language/reference/kind.md#keywords)
and [conditions on a part](../../language/reference/constraint.md#filter-and-unless).
