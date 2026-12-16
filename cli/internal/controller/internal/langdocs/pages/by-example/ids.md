---
title: Ids — The OpenFjord modeling language by example
---

# Ids

> Part of [the language by example](README.md).

A kind can tell the form of the ids of its things, from their fields and links.

<table>
<tr>
<td>

`id` in a kind tells the form of the ids of its things. Each part in braces names a field. The id of the web team is `team/web`.

</td>
<td>

```yaml
# defs/service.of.yaml
Team:
  is: Kind
  definition: A group of people who build and run services.
  id: "team/{name}"
  fields:
    name:
      type: string
```

</td>
</tr>
<tr>
<td>

A part can also name a link that the kind counts as `exactly 1`. The part gives the id of the thing at the other end, so the id of a service starts with the id of its team.

</td>
<td>

```yaml
Service:
  is: Kind
  definition: A program that runs in production and answers requests.
  id: "{ownedBy}/service/{name}"
  fields:
    name:
      type: string
  links:
    ownedBy: exactly 1

ownedBy:
  is: Link
  from: Service
  to: Team
  reads: "{from} is owned by {to}"
  definition: The team builds and runs the service.
```

</td>
</tr>
<tr>
<td>

A narrower kind gets the id of the kind that it extends, or states its own, which replaces it.

</td>
<td>

```yaml
PublicService:
  is: Kind
  extends: Service
  definition: A service that customers call, with an address of its own.
  id: "public/{name}"
```

</td>
</tr>
<tr>
<td>

A file of facts in `docs/examples/` gives the checkout service a short id.

</td>
<td>

```yaml
# docs/examples/short-id.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Team, Service, ownedBy]

team/web:
  is: Fact
  kind: Team
  fields:
    name: web

service/checkout:
  is: Fact
  kind: Service
  fields:
    name: checkout
  links:
    ownedBy: team/web
```

</td>
</tr>
<tr>
<td>

A test names a wrong id under `rejected` with the kind and `id: true`. The shop service has the right id, and so does the public service.

</td>
<td>

```yaml
# tests/examples/short-id.of.yaml
import:
  - from: file:../../defs/service.of.yaml
    use: [Team, Service, PublicService, ownedBy]

shortId:
  is: Test
  says: The id of the checkout service does not start with the id of its team.
  facts:
    - name: team/web
      kind: Team
      fields:
        name: web
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
      links:
        ownedBy: team/web
    - name: team/web/service/shop
      kind: Service
      fields:
        name: shop
      links:
        ownedBy: team/web
    - name: public/store
      kind: PublicService
      fields:
        name: store
      links:
        ownedBy: team/web
  expect:
    rejected:
      - { kind: Service, id: true }
```

</td>
</tr>
</table>

`run` tells the id that the form gives:

```console
$ of-lang run ids/docs/examples/short-id.of.yaml
derived:
  nothing
rejected:
  Service.id: the id of service/checkout must be team/web/service/checkout, from the form "{ownedBy}/service/{name}" of Service
```

Each part must have a value: a field part is a required field or a field with
a default, and a link part is a link that the kind counts as `exactly 1`.

More about this: [ids of things](../../language/reference/kind.md#ids-of-things).
