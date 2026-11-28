---
title: Share the package — The of-lang tutorial
---

# Share the package

> Step 11 of [the tutorial](README.md).

List what other packages may use in `package.yaml`:

```yaml
# package.yaml
exports:
  kinds: [Book, ReferenceBook, Member, PremiumMember, Loan, Borrower]
  links: [lentBook, borrowedBy, hasBorrowed, sequelOf]
  valueTypes: [Genre, Isbn]
```

Another package declares that it depends on yours in its own
`package.yaml`:

<!-- snippet: skip, the manifest of another package -->
```yaml
# package.yaml
dependsOn:
  "@acme/library": ^0.1
```

Then each of its files imports only the names it needs:

<!-- snippet: skip, a file of another package -->
```yaml
# defs/loans.of.yaml
import:
  - from: pkg:@acme/library
    use: [Book, Member]
```

## What you can ask now

**What does this package offer other packages?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang exports
kinds:       Book, ReferenceBook, Member, PremiumMember, Loan, Borrower
links:       lentBook, borrowedBy, hasBorrowed, sequelOf
valueTypes:  Genre, Isbn
```

**What does another package use from it?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang deps
@acme/library ^0.1   uses Book, Member
```

## What you've built

- A **model**: Kinds, ValueTypes and Links, with plain definitions and link
  counts.
- **Rules**: Constraints that catch bad facts, and Derivatives that fill in
  connections.
- **Proof**: Tests that the rules catch what they should and nothing more,
  plus Questions that pin down answers.

The full package is in [`examples/library`](../../examples/library/).

More about this: [exports](../../language/reference/package.md#exports) and
[dependencies](../../language/reference/package.md#dependencies) in the
reference.
