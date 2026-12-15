---
title: Any of — The OpenFjord modeling language by example
---

# Any of

> Part of [the language by example](README.md).

Each condition in `filter` must hold. `any of` lists conditions, and holds
when one or more of them hold.

<table>
<tr>
<td>

Each service has a tier.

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
    tier:
      enum: [critical, standard]
```

</td>
</tr>
<tr>
<td>

A public service is a service that customers call.

</td>
<td>

```yaml
PublicService:
  is: Kind
  extends: Service
  definition: A service that customers call.
```

</td>
</tr>
<tr>
<td>

A test states three services. The database is critical, and the search
service is public.

</td>
<td>

```yaml
# tests/matches/database-and-search-are-critical-or-public.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service, PublicService]

databaseAndSearchAreCriticalOrPublic:
  is: Test
  says: The database service is critical, and the search service is a public service.
  facts:
    - name: service/database
      kind: Service
      fields:
        name: database
        tier: critical
    - name: service/search
      kind: PublicService
      fields:
        name: search
        tier: standard
    - name: service/reports
      kind: Service
      fields:
        name: reports
        tier: standard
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

`any of` is one condition of the `filter`. Its first condition holds for a
critical service.

</td>
<td>

```yaml
        filter:
          - any of:
              - node: $service
                field: tier
                equals:
                  value: critical
```

</td>
</tr>
<tr>
<td>

Its second condition holds for a public service.

</td>
<td>

```yaml
              - node: $service
                is a: PublicService
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find. One condition holds for the
database, and the other holds for the search service. No condition holds for
the reports service.

</td>
<td>

```yaml
        are:
          - $service: service/database
          - $service: service/search
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test any-of
✓ databaseAndSearchAreCriticalOrPublic   matched as expected
1 passed, 0 failed
```

More about this: [matches](../../language/reference/test.md#matches),
[filter and
unless](../../language/reference/constraint.md#filter-and-unless).
