---
title: Expect matches — The OpenFjord modeling language by example
---

# Expect matches

> Part of [the language by example](README.md).

A test can give a pattern and tell what the pattern must find in the facts
of the test.

<table>
<tr>
<td>

A team owns a service.

</td>
<td>

```yaml
# defs/service.of.yaml
Service:
  is: Kind
  definition: A program that runs in production and answers requests.

Team:
  is: Kind
  definition: A group of people who build and run services.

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

A test that pins what a pattern finds goes in a file in `tests/matches/`.
`says` tells the result in plain words.

</td>
<td>

```yaml
# tests/matches/only-checkout-has-an-owner.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service, Team, ownedBy]

onlyCheckoutHasAnOwner:
  is: Test
  says: Only the checkout service has an owner.
```

</td>
</tr>
<tr>
<td>

The test holds its facts: one team and two services. The search service
has no owner.

</td>
<td>

```yaml
  facts:
    - name: team/payments
      kind: Team
    - name: service/checkout
      kind: Service
      links:
        ownedBy: team/payments
    - name: service/search
      kind: Service
```

</td>
</tr>
<tr>
<td>

`expect: matches:` is a list of patterns. The `match` of a pattern tells
what to find. A kind item gives a variable to the things of a kind:
`$service` represents each service in turn.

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

A link item is one link that must exist. Its `to` end is a kind alone, so
any team satisfies it.

</td>
<td>

```yaml
          - link: ownedBy
            from: $service
            to:   Team
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find. Each row gives a value to
each variable of the pattern. The pattern finds the checkout service only.
The rows found must be exactly the rows listed, in any order. `are: []`
tells that the pattern must find nothing.

</td>
<td>

```yaml
        are:
          - $service: service/checkout
```

</td>
</tr>
</table>

The pattern runs on the facts of the test, after the derivative rules add
their facts. Thus a pattern can find derived facts too.

`test` runs the test:

```console
$ of-lang test matches
✓ onlyCheckoutHasAnOwner   matched as expected
1 passed, 0 failed
```

More about this: [expect matches](../../language/reference/test.md#matches).
