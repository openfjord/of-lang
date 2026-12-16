---
title: Docs — The OpenFjord modeling language by example
---

# Docs

> Part of [the language by example](README.md).

A doc is a Markdown file in `defs/`, next to the definitions it tells
about. Its name ends in `.of.md`. Front matter gives it a name, and a kind
lists the docs that tell more about it.

<table>
<tr>
<td>

The doc `defs/personal-data.of.md` starts with front matter: a block of
YAML between two lines of `---`. Its one key, `doc`, is the name of the doc.
The rest is standard Markdown.

</td>
<td>

```markdown
---
doc: PersonalDataCare
---
# Personal data
```

</td>
</tr>
<tr>
<td>

The file of the kind imports the name of the doc from the doc, as any other
name of the package.

</td>
<td>

```yaml
# defs/data-class.of.yaml
import:
  - from: file:personal-data.of.md
    use: [PersonalDataCare]
```

</td>
</tr>
<tr>
<td>

The package defines the kind `DataClass`. `docs` lists the docs that tell
more about the kind.

</td>
<td>

```yaml
DataClass:
  is: Kind
  definition: A sort of data that needs care, such as personal data or payment data.
  docs: [PersonalDataCare]
```

</td>
</tr>
<tr>
<td>

A link connects `DataClass` to the rest of the package: a table holds data
of each class. A kind that nothing refers to is an error ([connected
definitions](../../language/reference/package.md#connected-definitions)).

</td>
<td>

```yaml
Table:
  is: Kind
  definition: A set of rows in a database that all have the same columns.

holdsData:
  is: Link
  from: Table
  to: DataClass
  reads: "{from} holds {to}"
  definition: Some columns of the table contain data of this sort.
```

</td>
</tr>
</table>

The doc tells why each team must know which tables hold personal data. It
embeds the definition of the kind with `![](data-class.of.yaml#DataClass)`,
and it has a Markdown link to the kind: `[DataClass](data-class.of.yaml#DataClass)`.
The part after `#` is the name of a statement. A doc with no front matter
has no name: a different doc must link to it. `check` makes sure that each
Markdown link and each embed points to a statement that exists:

```console
$ of-lang check docs
ok
```

The `docs/` folder at the top of a package is for documentation about the
package, such as how to use it. The tool does not read it.

More about this: [docs](../../language/reference/package.md#docs) and
[the name of a doc](../../language/reference/package.md#the-name-of-a-doc).
