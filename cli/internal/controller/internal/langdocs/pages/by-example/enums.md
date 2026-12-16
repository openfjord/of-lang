---
title: Enums — The OpenFjord modeling language by example
---

# Enums

> Part of [the language by example](README.md).

A field with `enum` has a fixed list of values. A fact gives one value from
the list.

<table>
<tr>
<td>

Each table has a `name`, which can be any text.

</td>
<td>

```yaml
# defs/table.of.yaml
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

`enum` lists the values that `sensitivity` can have. The data in a table
is public, internal or confidential, and nothing else.

</td>
<td>

```yaml
    sensitivity:
      enum: [public, internal, confidential]
```

</td>
</tr>
<tr>
<td>

A link connects `Table` to the rest of the package: a table refers to the
tables whose rows it names. A kind that nothing refers to is an error
([connected
definitions](../../language/reference/package.md#connected-definitions)).

</td>
<td>

```yaml
refersTo:
  is: Link
  from: Table
  to: Table
  reads: "{from} refers to {to}"
  definition: Some columns of the first table hold keys of rows in the second table.
```

</td>
</tr>
<tr>
<td>

A test states two tables. Each one gives a sensitivity from the list.

</td>
<td>

```yaml
# tests/matches/only-customers-is-confidential.of.yaml
import:
  - from: file:../../defs/table.of.yaml
    use: [Table]

onlyCustomersIsConfidential:
  is: Test
  says: Only the customers table is confidential.
  facts:
    - name: table/products
      kind: Table
      fields:
        name: products
        sensitivity: public
    - name: table/customers
      kind: Table
      fields:
        name: customers
        sensitivity: confidential
```

</td>
</tr>
<tr>
<td>

The pattern under `matches` finds the confidential tables. A condition
compares the field with a value from the list.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Table, as: $table }
        filter:
          - node: $table
            field: sensitivity
            equals:
              value: confidential
```

</td>
</tr>
<tr>
<td>

`are` lists the rows that the pattern must find: the customers table.

</td>
<td>

```yaml
        are:
          - $table: table/customers
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test enums
✓ onlyCustomersIsConfidential   matched as expected
1 passed, 0 failed
```

More about this: [the keywords of a field](../../language/reference/kind.md#keywords)
and [the field rules](../../language/reference/kind.md#field-rules).
