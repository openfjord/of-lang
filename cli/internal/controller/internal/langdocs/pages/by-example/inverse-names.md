---
title: Inverse names — The OpenFjord modeling language by example
---

# Inverse names

> Part of [the language by example](README.md).

An inverse name is a name for a link in the opposite direction. It adds no
link: it is the same link, read the other way.

<table>
<tr>
<td>

The link `ownedBy` goes from a service to a team.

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

`inverse` gives the name `ownsService` to the opposite direction, from a
team to a service. An inverse name follows the same rules as the name of
a link.

</td>
<td>

```yaml
  inverse: ownsService
```

</td>
</tr>
<tr>
<td>

A test states two teams and two services under `facts:`. The checkout
service gives the link by its own name.

</td>
<td>

```yaml
# tests/examples/two-teams.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service, Team, ownedBy, ownsService]

twoTeams:
  is: Test
  says: Each of the two teams owns one service.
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

A fact can use the inverse name. This link on the catalog team states the
same fact as `ownedBy: team/catalog` on the search service.

</td>
<td>

```yaml
    - name: team/catalog
      kind: Team
      links:
        ownsService: service/search
```

</td>
</tr>
<tr>
<td>

The test expects that the link holds from the search service to the
catalog team, although no fact states it in that direction.

</td>
<td>

```yaml
  expect:
    derived:
      - link: ownedBy
        from: service/search
        to:   team/catalog
```

</td>
</tr>
<tr>
<td>

A pattern can also use the inverse name. The pattern under `matches` starts
at the team.

</td>
<td>

```yaml
    matches:
      - match:
          - kind: { name: Team, as: $team }
          - link: ownsService
            from: $team
            to:   Service
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find: the two teams. It does not
matter which name the fact uses.

</td>
<td>

```yaml
        are:
          - $team: team/payments
          - $team: team/catalog
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test inverse-names
✓ twoTeams   derived and matched as expected
1 passed, 0 failed
```

More about this: [what links imply](../../language/reference/link.md#what-links-imply), [the rules for facts](../../language/reference/fact.md#rules)
and [matches](../../language/reference/test.md#matches).
