---
title: Variants — The OpenFjord modeling language by example
---

# Variants

> Part of [the language by example](README.md).

Some values have one of a small number of shapes. `oneOf` on a field lists
the shapes, and each value matches exactly one of them.

<table>
<tr>
<td>

A service tells how many replicas it runs. Some services always run the
same number, and other services run more replicas when they get more
requests. Thus, `scaling` has two shapes.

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
    scaling:
      oneOf:
```

</td>
</tr>
<tr>
<td>

Each choice is a schema. The first choice is an object with one number of
replicas. Its `variant` part has a fixed value, which `const` gives.

</td>
<td>

```yaml
        - type: object
          properties:
            variant:
              const: fixed
            replicas:
              type: integer
```

</td>
</tr>
<tr>
<td>

The second choice is an object with the smallest and the largest number
of replicas. Its `variant` part has a different fixed value, so a reader
can see which shape a value has.

</td>
<td>

```yaml
        - type: object
          properties:
            variant:
              const: automatic
            minReplicas:
              type: integer
            maxReplicas:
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

A test holds two services. The database always runs three replicas, and
the checkout service runs from two to ten.

</td>
<td>

```yaml
# tests/matches/only-the-database-has-fixed-replicas.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service]

onlyTheDatabaseHasFixedReplicas:
  is: Test
  says: Only the database service has a fixed number of replicas.
  facts:
    - name: service/database
      kind: Service
      fields:
        name: database
        scaling:
          variant: fixed
          replicas: 3
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
        scaling:
          variant: automatic
          minReplicas: 2
          maxReplicas: 10
```

</td>
</tr>
<tr>
<td>

A condition reads a part of the value with `part`. The pattern under
`matches` uses the `variant` part to find the services with a fixed number
of replicas. `are` lists the rows that the pattern must find: the database
only.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Service, as: $service }
        filter:
          - node: $service
            field: scaling
            part: variant
            equals:
              value: fixed
        are:
          - $service: service/database
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test variants
✓ onlyTheDatabaseHasFixedReplicas   matched as expected
1 passed, 0 failed
```

More about this: [variants](../../language/reference/kind.md#variants) and
[the field rules](../../language/reference/kind.md#field-rules).
