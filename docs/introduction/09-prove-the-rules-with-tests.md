---
title: Prove the rules with Tests — The of-lang tutorial
---

# Prove the rules with Tests

> Step 9 of [the tutorial](README.md).

A **Test** is a set of facts plus the expected outcome. Put it in `tests/`
and import what it uses. Its facts go inside it, under `facts`:

```yaml
# tests/lending-a-reference-book.of.yaml
import:
  - from: file:../defs/library.of.yaml
    use: [ReferenceBook, Member, Loan, lentBook, borrowedBy, referenceBookIsNotLent]

lendingAReferenceBook:
  is: Test
  says: Ana borrows an atlas, which is a reference book. The loan breaks the rule.
  facts:
    - name: book/atlas
      kind: ReferenceBook
      fields: { title: World Atlas, isbn: "9780000000001", pages: 300 }
    - name: member/ana
      kind: Member
      fields: { name: Ana }
    - name: loan/2
      kind: Loan
      fields: { due: 2026-12-20 }
      links:
        lentBook: book/atlas
        borrowedBy: member/ana
  expect:
    rejected:
      - referenceBookIsNotLent
```

Each fact in the list has a `name` and needs no `is: Fact`, since everything
under `facts` is a fact. The facts belong to that test alone: the checker
runs each test against the model with only that test's facts. Two tests in
one file can each have their own `member/ana` without clashing, and a fact
added for one test can never change another test's result.

What `expect` can say:

- `rejected:` lists the rules that must break. A broken link count is written
  as `{ kind: Loan, link: lentBook }`.
- `{}` means no rule may break, so you can show that a valid case passes.
- `derived:` / `notDerived:` list connections a Derivative must or must not
  add, such as `{ link: hasBorrowed, from: member/ana, to: book/dune }`.
- At the model level, `derived:` can also check the model's own logic, such
  as `{ kind: ReferenceBook, is a: Book }`.

> Write both kinds for every rule: one test that breaks it and one that
> doesn't.

## Pin what a pattern finds

A test can also say what a pattern must find in its facts. Put the
pattern under `matches` in `expect`, and list the rows it must find under
`are`:

```yaml
# tests/only-ana-has-borrowed-dune.of.yaml
import:
  - from: file:../defs/library.of.yaml
    use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]

onlyAnaHasBorrowedDune:
  is: Test
  says: Ana borrows Dune, and Ben borrows nothing. Only Ana has borrowed Dune.
  facts:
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
  expect:
    matches:
      - match:
          - kind: { name: Member, as: $member }
          - link: hasBorrowed
            from: $member
            to:   book/dune
        are:
          - $member: member/ana
```

The pattern is written like the `match` of a rule, and `to: book/dune`
names a fact of the test. It runs after the derivative rules, so it sees
the `hasBorrowed` link that `memberHasBorrowedBook` adds. Each row under
`are` gives each placeholder a fact: the test passes only if the pattern
finds exactly those rows. Ben has borrowed nothing, so he is not a row.
`are: []` says that the pattern must find nothing.

## What you can ask now

**Do the rules behave as intended?**

```console
$ of-lang test
✓ lendingAReferenceBook    rejected by referenceBookIsNotLent, as expected
✓ onlyAnaHasBorrowedDune   matched as expected
2 passed, 0 failed
```

**Which rules aren't tested yet?**

```console
$ of-lang test --coverage
referenceBookIsNotLent        broken by 1 test, passed by none
memberHoldsAtMostThreeLoans   broken by none, passed by 1 test
sequelsDoNotLoop              no tests
memberHasBorrowedBook         matched by 1 test
```

Next: [Share the package](10-share-the-package.md).

More about this: [tests](../../language/reference/test.md),
[derived terms](../../language/reference/test.md#derived-terms) and
[matches](../../language/reference/test.md#matches) in the reference.
