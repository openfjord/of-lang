---
title: Derivatives together — The OpenFjord modeling language by example
---

# Derivatives together

> Part of [the language by example](README.md).

Derivatives run again and again, until a pass adds nothing. Thus a
derivative can match a link that a derivative adds.

<table>
<tr>
<td>

A service can store a data class, and a service can depend on another
service. Facts state these two links.

</td>
<td>

```yaml
# defs/data.of.yaml
Service:
  is: Kind
  definition: A program that runs in production and answers requests.

DataClass:
  is: Kind
  definition: A sort of data that needs care, such as personal data or payment data.

storesData:
  is: Link
  from: Service
  to: DataClass
  reads: "{from} stores {to}"
  definition: The service keeps data of the data class.

dependsOn:
  is: Link
  from: Service
  to: Service
  reads: "{from} depends on {to}"
  definition: The first service calls the second service directly.
```

</td>
</tr>
<tr>
<td>

No fact states `handlesData`. Two derivatives add it.

</td>
<td>

```yaml
handlesData:
  is: Link
  from: Service
  to: DataClass
  reads: "{from} handles {to}"
  definition: Data of the data class passes through the service.
```

</td>
</tr>
<tr>
<td>

The first derivative matches only stated facts.

</td>
<td>

```yaml
dataFromStore:
  is: Rule
  type: derivative
  says: A service handles each data class that it stores.
  match:
    - kind: { name: Service, as: $service }
    - kind: { name: DataClass, as: $data }
    - link: storesData
      from: $service
      to:   $data
  derive:
    - link: handlesData
      from: $service
      to:   $data
```

</td>
</tr>
<tr>
<td>

The second derivative matches `handlesData`, the link that the first
derivative adds.

</td>
<td>

```yaml
dataFromDependency:
  is: Rule
  type: derivative
  says: A service handles each data class that one of the services it depends on handles.
  match:
    - kind: { name: Service, as: $service }
    - kind: { name: Service, as: $other }
    - kind: { name: DataClass, as: $data }
    - link: dependsOn
      from: $service
      to:   $other
    - link: handlesData
      from: $other
      to:   $data
```

</td>
</tr>
<tr>
<td>

It also adds `handlesData`. Thus one pass can add a fact that the same
derivative matches in the pass after it.

</td>
<td>

```yaml
  derive:
    - link: handlesData
      from: $service
      to:   $data
```

</td>
</tr>
<tr>
<td>

A file of facts states a chain of three services. The checkout service depends
on the orders service, the orders service depends on the database, and the
database stores personal data.

</td>
<td>

```yaml
# docs/examples/data-in-the-database.of.yaml
import:
  - from: file:../../defs/data.of.yaml
    use: [Service, DataClass, storesData, dependsOn]

data/personal:
  is: Fact
  kind: DataClass

service/database:
  is: Fact
  kind: Service
  links:
    storesData: data/personal

service/orders:
  is: Fact
  kind: Service
  links:
    dependsOn: service/database

service/checkout:
  is: Fact
  kind: Service
  links:
    dependsOn: service/orders
```

</td>
</tr>
</table>

`why` shows why a fact holds, down to the facts that the file states:

```console
$ of-lang -C derivatives-together why service/checkout handlesData data/personal
service/checkout handles data/personal
  by dataFromDependency, because:
    service/checkout depends on service/orders
    service/orders handles data/personal
      by dataFromDependency, because:
        service/orders depends on service/database
        service/database handles data/personal
          by dataFromStore, because:
            service/database stores data/personal
```

More about this: [how derivatives run](../../language/reference/derivative.md#how-derivatives-run)
and [explanations](../../language/reference/derivative.md#explanations).
