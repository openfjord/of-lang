---
title: Infer with a Derivative — The of-lang tutorial
---

# Infer with a Derivative

> Step 8 of [the tutorial](README.md).

A **Derivative** uses the same pattern, but adds a connection instead of
reporting one:

```yaml
# defs/library.of.yaml
memberHasBorrowedBook:
  is: Derivative
  says: A member has borrowed each book that one of their loans lends.
  match:
    - kind: { name: Member, as: $member }
    - kind: { name: Book, as: $book }
    - kind: { name: Loan, as: $loan }
    - link: borrowedBy
      from: $loan
      to:   $member
    - link: lentBook
      from: $loan
      to:   $book
  derive:
    - link: hasBorrowed
      from: $member
      to:   $book
```

Define `hasBorrowed` as a Link like any other. Nobody writes it by hand.

## What you can ask now

**What do we know about Ana now?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang show member/ana
member/ana is a Member
  name: Ana
  member/ana has loan loan/1
  member/ana has borrowed book/dune      (derived)
```

**Why does the model think Ana borrowed Dune?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang why member/ana hasBorrowed book/dune
member/ana has borrowed book/dune
  by memberHasBorrowedBook, because:
    loan/1 is borrowed by member/ana
    loan/1 is for the book book/dune
```

Next: [Prove the rules with Tests](09-prove-the-rules-with-tests.md).

More about this: [derivatives](../../language/reference/derivative.md) in the
reference.
