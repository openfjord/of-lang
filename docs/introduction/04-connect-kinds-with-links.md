---
title: Connect Kinds with Links — The of-lang tutorial
---

# Connect Kinds with Links

> Step 4 of [the tutorial](README.md).

A loan joins a book to a member. Define the Kind, and say how many of each
link it must have:

```yaml
# defs/library.of.yaml
Loan:
  is: Kind
  definition: One book lent to one member until a due date.
  fields:
    due: { type: string }
  links:
    lentBook:   exactly 1
    borrowedBy: exactly 1
```

Then define each **Link**, a named one-way connection from one Kind to
another:

```yaml
# defs/library.of.yaml
lentBook:
  is: Link
  from: Loan
  to: Book
  reads: "{from} is for the book {to}"
  definition: The book that the loan lends out.

borrowedBy:
  is: Link
  from: Loan
  to: Member
  reads: "{from} is borrowed by {to}"
  definition: The member who took the book home.
  inverse: hasLoan
```

- `reads` turns every connection into a sentence.
- `inverse` names the reverse direction: a Member `hasLoan` a Loan.
- The counts on the Kind (`exactly 1`, `at most 1`, `at least 1`) are
  already rules. A loan with no book breaks one.

A link that passes along gets `chains: true`. For example, take
`referredBy` between members: if Ana was referred by Ben and Ben by Cy, then
Ana was referred by Cy.

## What you can ask now

**What must a loan be connected to?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang explain Loan
Loan (Kind)
  One book lent to one member until a due date.
  fields:
    due          string    required
  links:
    lentBook     exactly 1   a Loan is for a Book
    borrowedBy   exactly 1   a Loan is borrowed by a Member
```

**How is a member connected to a book?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang path Member Book
Member  —hasLoan→  Loan  —lentBook→  Book
```

Next: [Special cases and alternatives](05-special-cases-and-alternatives.md).

More about this: [links](../../language/reference/link.md) and
[links of a thing](../../language/reference/kind.md#links-of-a-thing) in the
reference.
