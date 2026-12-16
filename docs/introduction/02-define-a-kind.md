---
title: Define a Kind — The of-lang tutorial
---

# Define a Kind

> Step 2 of [the tutorial](README.md).

A **Kind** is a category of thing. Start with a book, in
`defs/library.of.yaml`:

```yaml
# defs/library.of.yaml
Book:
  is: Kind
  definition: A title the library holds. Copies of it may be lent.
  examples: [Dune, The Hobbit]
  notExamples:
    - a magazine issue, which the library never lends
  fields:
    title:  { type: string }
    pages:  { type: integer }
    series: { type: string, optional: true }
```

- `definition` is the meaning in plain language.
- `examples` and `notExamples` mark the boundary, especially the near
  misses.
- `fields` are plain values. They're required unless marked `optional`.

Add a member the same way:

```yaml
# defs/library.of.yaml
Member:
  is: Kind
  definition: A person with a library card.
  fields:
    name: { type: string }
```

Each kind must be connected to the rest of the package: a kind that nothing
refers to adds nothing that the package can use, and `check` reports it. Say
that a member has borrowed books, with a **Link**:

```yaml
# defs/library.of.yaml
hasBorrowed:
  is: Link
  from: Member
  to: Book
  reads: "{from} has borrowed {to}"
  definition: The member took the book home on one of their loans.
```

[Step 4](04-connect-kinds-with-links.md) explains links. A kind that is a
placeholder for later can have `future: true` instead
([connected definitions](../../language/reference/package.md#connected-definitions)).

## What you can ask now

**What kinds of thing does the model know about?**

```console
$ of-lang explain
Book     A title the library holds. Copies of it may be lent.
Member   A person with a library card.
```

**What is a Book?**

```console
$ of-lang explain Book
Book (Kind)
  A title the library holds. Copies of it may be lent.
  examples:      Dune, The Hobbit
  not examples:  a magazine issue, which the library never lends
  fields:
    title    string    required
    pages    integer   required
    series   string    optional
```

**How is a member connected to a book?**

```console
$ of-lang explain Member Book
is a:   no: nothing makes a Member a Book
links:  Member  —hasBorrowed→  Book
```

Next: [Shape values with a ValueType](03-shape-values-with-a-value-type.md).

More about this: [kinds](../../language/reference/kind.md) and
[fields](../../language/reference/kind.md#fields) in the reference.
