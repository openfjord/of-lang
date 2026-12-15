---
title: Unions — The OpenFjord modeling language by example
---

# Unions

> Part of [the language by example](README.md).

Sometimes a kind is exactly one of a fixed list of kinds, and nothing else.
`oneOf` on a kind states this. Such a kind is a union.

<table>
<tr>
<td>

The product has services and tables. A service uses the two of them to do
its work.

</td>
<td>

```yaml
# defs/resource.of.yaml
Service:
  is: Kind
  definition: A program that runs in production and answers requests.
  fields:
    name:
      type: string

Table:
  is: Kind
  definition: A set of rows with the same columns, in a database.
  fields:
    name:
      type: string
```

</td>
</tr>
<tr>
<td>

`oneOf` lists the kinds that together make up `Resource`. Each resource is
a service or a table, and never both. A union has no fields. The listed
kinds keep their own fields.

</td>
<td>

```yaml
Resource:
  is: Kind
  definition: Something that a service needs to do its work.
  oneOf: [Service, Table]
```

</td>
</tr>
<tr>
<td>

A link can end at the union. Then it can end at a service or at a table.

</td>
<td>

```yaml
usesResource:
  is: Link
  from: Service
  to: Resource
  reads: "{from} uses {to}"
  definition: The service needs the resource to do its work.
```

</td>
</tr>
<tr>
<td>

A test with no facts can check terms. This test expects what the
definitions derive about the kinds: a service is a resource, and a
service is never a table.

</td>
<td>

```yaml
# tests/examples/a-checkout.of.yaml
import:
  - from: file:../../defs/resource.of.yaml
    use: [Service, Table, Resource]

aCheckout:
  is: Test
  says: The checkout service uses a service and a table, and each one is a resource.
  expect:
    derived:
      - kind: Service
        is a: Resource
      - kind: Service
        never is: Table
```

</td>
</tr>
<tr>
<td>

A second test holds one table and two services. A fact names a listed kind
as its `kind`, and never the union.

</td>
<td>

```yaml
# tests/matches/checkout-uses-two-resources.of.yaml
import:
  - from: file:../../defs/resource.of.yaml
    use: [Service, Resource, usesResource, Table]

checkoutUsesTwoResources:
  is: Test
  says: The checkout service uses the orders service and the customers table. Each is a resource.
  facts:
    - name: table/customers
      kind: Table
      fields:
        name: customers
    - name: service/orders
      kind: Service
      fields:
        name: orders
```

</td>
</tr>
<tr>
<td>

The checkout service uses a service and a table through the same link.

</td>
<td>

```yaml
    - name: service/checkout
      kind: Service
      fields:
        name: checkout
      links:
        usesResource: [service/orders, table/customers]
```

</td>
</tr>
<tr>
<td>

The pattern under `matches` can match the union. It finds each resource
that the checkout service uses. `are` lists the rows that the pattern must
find: one with a service and one with a table.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Service, as: $service }
          - kind: { name: Resource, as: $resource }
          - link: usesResource
            from: $service
            to:   $resource
        filter:
          - node: $service
            equals:
              value: service/checkout
        are:
          - { $service: service/checkout, $resource: service/orders }
          - { $service: service/checkout, $resource: table/customers }
```

</td>
</tr>
</table>

`test` runs the two tests:

```console
$ of-lang test unions
✓ aCheckout                  derived as expected
✓ checkoutUsesTwoResources   matched as expected
2 passed, 0 failed
```

More about this: [unions](../../language/reference/kind.md#unions),
[derived terms](../../language/reference/test.md#derived-terms),
[expect matches](../../language/reference/test.md#matches).
