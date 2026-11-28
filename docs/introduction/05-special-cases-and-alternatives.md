---
title: Special cases and alternatives — The of-lang tutorial
---

# Special cases and alternatives

> Step 5 of [the tutorial](README.md).

A reference book is a book with one extra rule attached, so it **extends**
Book and inherits its fields and links:

```yaml
# defs/library.of.yaml
ReferenceBook:
  is: Kind
  extends: Book
  definition: A book that must stay in the building.
```

A premium member is a member with a higher loan limit:

```yaml
# defs/library.of.yaml
PremiumMember:
  is: Kind
  extends: Member
  definition: A member who pays for a higher loan limit.
```

Partner libraries can borrow too. A Kind that is "either this or that" uses
`oneOf`:

```yaml
# defs/library.of.yaml
Borrower:
  is: Kind
  definition: Anyone who can take a loan.
  oneOf: [Member, PartnerLibrary]
```

```yaml
# defs/library.of.yaml
PartnerLibrary:
  is: Kind
  definition: Another library that borrows books on behalf of its own readers.
  fields:
    name: { type: string }
```

Point `borrowedBy` at `Borrower` instead of `Member`, and it accepts both.

## What you can ask now

**Is a reference book a book?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang is-a ReferenceBook Book
yes: ReferenceBook extends Book
```

**How do the kinds fit together?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang kinds --tree
Book
└─ ReferenceBook
Member
└─ PremiumMember
PartnerLibrary
Loan
Borrower = Member | PartnerLibrary
```

Next: [Write Facts](06-write-facts.md).

More about this: [extends](../../language/reference/kind.md#kind-rules) and
[unions](../../language/reference/kind.md#unions) in the reference.
