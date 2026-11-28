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

`given` can also hold the facts themselves, in the same form as the `facts`
of a test. These facts belong to that question alone, so they suit a case
that no other question needs:

<!-- snippet: skip, a question that the package of this step does not have, so that the output of the tests below stays as it is -->
```yaml
# tests/two-members-borrow-dune.of.yaml
import:
  - from: file:../defs/library.of.yaml
    use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]

whoHasBorrowedDuneWithBen:
  is: Question
  asks: Which members have borrowed Dune, when Ben borrows it after Ana?
  given:
    - name: book/dune
      kind: Book
      fields: { title: Dune, isbn: "9780441013593", pages: 412 }
    - name: member/ana
      kind: Member
      fields: { name: Ana }
    - name: member/ben
      kind: Member
      fields: { name: Ben }
    - name: loan/1
      kind: Loan
      fields: { due: 2026-12-15 }
      links:
        lentBook: book/dune
        borrowedBy: member/ana
    - name: loan/3
      kind: Loan
      fields: { due: 2027-01-05 }
      links:
        lentBook: book/dune
        borrowedBy: member/ben
  match:
    - kind: { name: Member, as: $member }
    - link: hasBorrowed
      from: $member
      to:   book/dune
  expect:
    $member: [member/ana, member/ben]
```

Use a file in `examples/` for a case worth keeping, which other questions
can ask about too.

## What you can ask now

**Who has borrowed Dune?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang ask whoHasBorrowedDune
Which members have borrowed Dune?
  $member: member/ana
```

**Is the answer still the one we pinned?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang test
✓ lendingAReferenceBook   rejected by referenceBookIsNotLent, as expected
✓ whoHasBorrowedDune      answer matches
2 passed, 0 failed
```

Next: [Share the package](11-share-the-package.md).

More about this: [questions](../../language/reference/test.md#questions) in
the reference.
