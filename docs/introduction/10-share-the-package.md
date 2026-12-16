---
title: Share the package — The of-lang tutorial
---

# Share the package

> Step 10 of [the tutorial](README.md).

List what other packages may use in `package.of.yaml`:

```yaml
# package.of.yaml
exports:
  kinds: [Book, ReferenceBook, Member, PremiumMember, Loan, Borrower]
  links: [lentBook, borrowedBy, hasBorrowed, sequelOf]
  valueTypes: [Genre, Isbn]
```

Another package declares that it depends on yours in its own
`package.of.yaml`:

<!-- snippet: skip, the manifest of another package -->
```yaml
# package.of.yaml
dependsOn:
  "@acme/library": ^0.1
```

The tool finds `@acme/library` in that package's
`.of-lang/packages/@acme/library/`, or in `~/.of-lang/packages/@acme/library/`
for every package of the computer:

```text
loans/
  package.of.yaml
  .of-lang/
    packages/
      @acme/
        library/    ← your package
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

```console
$ of-lang pkg info
@acme/library 0.1.0
authors:              Ana Lima <ana@acme.example>
purpose:              knowledge
defines:              7 kinds, 2 value types, 4 links, 3 constraint rules, 1 derivative rule
exports kinds:        Book, ReferenceBook, Member, PremiumMember, Loan, Borrower
exports links:        lentBook, borrowedBy, hasBorrowed, sequelOf
exports value types:  Genre, Isbn
```

**What does another package use from it?**

<!-- snippet: skip, the output in the other package, which the tutorial does not have -->
```console
$ of-lang pkg info
@acme/loans 0.1.0
authors:     Ben Okafor
purpose:     knowledge
defines:     1 kind, 2 links
exports:     nothing
depends on:  @acme/library ^0.1, uses Book, Member
```

## What you've built

- A **model**: Kinds, ValueTypes and Links, with plain definitions and link
  counts.
- **Rules**: constraint rules that catch bad facts, and derivative rules
  that fill in connections.
- **Proof**: Tests that the rules catch what they should and nothing more,
  and that pin down what a pattern finds.

The full package is in [`examples/library`](../../examples/library/).

More about this: [exports](../../language/reference/package.md#exports) and
[dependencies](../../language/reference/package.md#dependencies) in the
reference.
