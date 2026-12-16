---
title: Infer with a Derivative — The of-lang tutorial
---

# Infer with a Derivative

> Step 8 of [the tutorial](README.md).

A **Rule** with `type: derivative` uses the same pattern, but adds a
connection instead of reporting one:

```yaml
# defs/library.of.yaml
memberHasBorrowedBook:
  is: Rule
  type: derivative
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

`hasBorrowed` is the link of [step 2](02-define-a-kind.md). Now nobody
writes it by hand: the derivative adds it for each loan.

## What you can ask now

**What do we know about Ana now?**

```console
$ of-lang why --facts docs/examples/busy-week.of.yaml member/ana
member/ana is a Member
  name: Ana
  member/ana has loan loan/1
  member/ana has borrowed book/dune      (derived)
```

**Why does the model think Ana borrowed Dune?**

```console
$ of-lang why --facts docs/examples/busy-week.of.yaml member/ana hasBorrowed book/dune
member/ana has borrowed book/dune
  by memberHasBorrowedBook, because:
    loan/1 is borrowed by member/ana
    loan/1 is for book/dune
```

Next: [Prove the rules with Tests](09-prove-the-rules-with-tests.md).

More about this: [derivative rules](../../language/reference/derivative.md) in the
reference.
