---
title: Defaults — The OpenFjord modeling language by example
---

# Defaults

> Part of [the language by example](README.md).

A field with a `default` has that value when a fact does not give one.

<table>
<tr>
<td>

A field is required, unless it says something else. Each service must have
a `name`.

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

`tier` has a default. A service that gives no tier is `standard`.

</td>
<td>

```yaml
    tier:
      enum: [critical, standard]
      default: standard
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

To see the default at work, a test states two services. The first one gives
no tier.

</td>
<td>

```yaml
# tests/matches/only-search-is-standard.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service]

onlySearchIsStandard:
  is: Test
  says: Only the search service is standard.
  facts:
    - name: service/search
      kind: Service
      fields:
        name: search
```

</td>
</tr>
<tr>
<td>

The second one gives a tier of its own.

</td>
<td>

```yaml
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
        tier: critical
```

</td>
</tr>
<tr>
<td>

The pattern under `matches` finds the services that are standard.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Service, as: $service }
        filter:
          - node: $service
            field: tier
            equals:
              value: standard
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find. The pattern finds the search
service, although its fact does not state a tier.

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
$ of-lang test defaults
✓ onlySearchIsStandard   matched as expected
1 passed, 0 failed
```

More about this: [fields](../../language/reference/kind.md#fields).
