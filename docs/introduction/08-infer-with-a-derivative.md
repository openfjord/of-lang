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

**What does the model conclude from the loans?**

```console
$ of-lang run docs/examples/busy-week.of.yaml
derived:
  member/ana has borrowed book/dune  (derivative memberHasBorrowedBook)
rejected:
  nothing
```

Nobody wrote that Ana has borrowed Dune. The run derives it, and names the
derivative that added it.

Next: [Prove the rules with Tests](09-prove-the-rules-with-tests.md).

More about this: [derivative rules](../../language/reference/derivative.md) in the
reference.
