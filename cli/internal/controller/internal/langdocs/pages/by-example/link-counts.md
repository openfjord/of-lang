---
title: Link counts — The OpenFjord modeling language by example
---

# Link counts

> Part of [the language by example](README.md).

A kind can tell how many of a link each of its things has. It names only the
links that have a count.

<table>
<tr>
<td>

`links` in a kind gives a link a count. Each service has exactly one team
that owns it. The words of a count are `exactly`, `at least` and `at most`
with a number, and `none`.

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
  links:
    ownedBy: exactly 1
```

</td>
</tr>
<tr>
<td>

A kind can count a link by its inverse name. Then the count is for the
things at the end of the link: each team owns one or more services.

</td>
<td>

```yaml
Team:
  is: Kind
  definition: A group of people who build and run services.
  fields:
    name:
      type: string
  links:
    ownsService: at least 1
```

</td>
</tr>
<tr>
<td>

The link itself tells nothing about counts. A link that no kind counts can
occur any number of times.

</td>
<td>

```yaml
ownedBy:
  is: Link
  from: Service
  to: Team
  reads: "{from} is owned by {to}"
  definition: The team builds and runs the service.
  inverse: ownsService
```

</td>
</tr>
<tr>
<td>

A file of facts in `docs/examples/` states two teams.

</td>
<td>

```yaml
# docs/examples/service-without-team.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service, Team, ownedBy]

team/web:
  is: Fact
  kind: Team
  fields:
    name: web

team/data:
  is: Fact
  kind: Team
  fields:
    name: data
```

</td>
</tr>
<tr>
<td>

The web team owns the checkout service. Nobody owns the search service, and
the data team owns nothing.

</td>
<td>

```yaml
service/checkout:
  is: Fact
  kind: Service
  fields:
    name: checkout
  links:
    ownedBy: team/web

service/search:
  is: Fact
  kind: Service
  fields:
    name: search
```

</td>
</tr>
<tr>
<td>

A test holds the same facts under `facts:`. A file imports an inverse name
that it uses, as it imports a link.

</td>
<td>

```yaml
# tests/examples/service-without-team.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Service, Team, ownedBy, ownsService]

serviceWithoutTeam:
  is: Test
  says: A service with no team and a team with no service are rejected.
  facts:
    - name: team/web
      kind: Team
      fields:
        name: web
    - name: team/data
      kind: Team
      fields:
        name: data
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
      links:
        ownedBy: team/web
    - name: service/search
      kind: Service
      fields:
        name: search
```

</td>
</tr>
<tr>
<td>

A count has no name of its own. Under `rejected`, a test names it with the
kind that states it and the link.

</td>
<td>

```yaml
  expect:
    rejected:
      - { kind: Service, link: ownedBy }
      - { kind: Team, link: ownsService }
```

</td>
</tr>
</table>

`run` shows each broken count. The tool writes the message from the `reads`
sentence of the link:

```console
$ of-lang run link-counts/docs/examples/service-without-team.of.yaml
derived:
  nothing
rejected:
  Team.ownsService: a Service is owned by team/data: a Team needs at least 1, and team/data has 0
  Service.ownedBy: service/search is owned by a Team: a Service needs exactly 1, and service/search has 0
```

A rule that needs more than a count of one link is a constraint with
[`count`](count.md).

More about this: [links of a thing](../../language/reference/kind.md#links-of-a-thing).
