---
title: Shape values with a ValueType — The of-lang tutorial
---

# Shape values with a ValueType

> Step 3 of [the tutorial](README.md).

When a field allows only certain values, define the shape once as a
**ValueType**:

```yaml
# defs/library.of.yaml
Genre:
  is: ValueType
  definition: The shelf section a book is filed under.
  type: string
  enum: [fiction, history, science, reference]

Isbn:
  is: ValueType
  definition: The 13-digit number printed on a book.
  type: string
  pattern: "^[0-9]{13}$"
```

Use them as field types on `Book`:

<!-- snippet: part, two fields that the step adds to Book -->
```yaml
# defs/library.of.yaml
    isbn:  { type: Isbn }
    genre: { type: Genre, default: fiction }
```

## What you can ask now

**Which genres can a book have?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang explain Genre
Genre (ValueType)
  The shelf section a book is filed under.
  one of:  fiction, history, science, reference
```

**Is this a valid ISBN?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang validate Isbn 978044101359
✗ "978044101359" is not an Isbn: it must match ^[0-9]{13}$
```

Next: [Connect Kinds with Links](04-connect-kinds-with-links.md).

More about this: [value types](../../language/reference/kind.md#value-types)
in the reference.
