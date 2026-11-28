---
title: Ask a Question — The of-lang tutorial
---

# Ask a Question

> Step 10 of [the tutorial](README.md).

A **Question** runs a pattern over a file of facts and pins the expected
answer:

```yaml
# tests/who-has-borrowed-dune.of.yaml
whoHasBorrowedDune:
  is: Question
  asks: Which members have borrowed Dune?
  given: file:../examples/busy-week.of.yaml
  match:
    - kind: { name: Member, as: $member }
    - link: hasBorrowed
      from: $member
      to:   book/dune
  expect:
    $member: [member/ana]
```

`given` takes one of two forms: a reference to a file of facts in `examples/`, as above, so several questions can share one set of facts; or a list of inline facts, in the same shape as a test's `facts`, which belong to that question alone.

```yaml
# tests/who-has-borrowed-the-hobbit.of.yaml
whoHasBorrowedTheHobbit:
  is: Question
  asks: Which members have borrowed The Hobbit?
  given:
    - name: book/hobbit
      kind: Book
      fields: { title: The Hobbit, isbn: "9780547928227", pages: 310 }
    - name: member/ben
      kind: Member
      fields: { name: Ben }
    - name: loan/3
      kind: Loan
      fields: { due: 2026-12-22 }
      links:
        lentBook: book/hobbit
        borrowedBy: member/ben
  match:
    - kind: { name: Member, as: $member }
    - link: hasBorrowed
      from: $member
      to:   book/hobbit
  expect:
    $member: [member/ben]
```

## What you can ask now

**Who has borrowed Dune?**

```console
$ of-lang ask whoHasBorrowedDune
Which members have borrowed Dune?
  $member: member/ana
```

**Is the answer still the one we pinned?**

```console
$ of-lang test
✓ lendingAReferenceBook     rejected by referenceBookIsNotLent, as expected
✓ whoHasBorrowedDune        answer matches
✓ whoHasBorrowedTheHobbit   answer matches
3 passed, 0 failed
```

Next: [Share the package](11-share-the-package.md).

More about this: [questions](../../language/reference/test.md#questions) in
the reference.
