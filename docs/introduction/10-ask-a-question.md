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
