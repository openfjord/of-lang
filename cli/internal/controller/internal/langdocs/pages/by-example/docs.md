---
title: Docs — The OpenFjord modeling language by example
---

# Docs

> Part of [the language by example](README.md).

A doc is a Markdown file in `defs/`, next to the definitions it tells
about. Its name ends in `.of.md`. A section of it can have a name, and a
kind lists the sections that tell more about it.

<table>
<tr>
<td>

The doc `defs/personal-data.of.md` is standard Markdown. Its `##` heading is
in Title Case, so the section that the heading starts has a name: the words
with no spaces, `PersonalDataCare`. A heading in plain words gives no name.

</td>
<td>

```markdown
# Personal data

## Personal Data Care
```

</td>
</tr>
<tr>
<td>

The file of the kind imports the name of the section from the doc, as any other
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

The package defines the kind `DataClass`. `docs` lists the sections of
docs that tell more about the kind.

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
The part after `#` is the name of a statement. A link to a section of a doc
uses the id that GitHub makes for its heading, such as
`[care](personal-data.of.md#personal-data-care)`. A doc that no kind lists
must
have a different doc that links to it. `check` makes sure that each
Markdown link and each embed points to a statement or a heading that
exists:

```console
$ of-lang check docs
ok
```

The `docs/` folder at the top of a package is for documentation about the
package, such as how to use it. The tool does not read it.

More about this: [docs](../../language/reference/package.md#docs) and
[the names of a doc](../../language/reference/package.md#the-names-of-a-doc).
