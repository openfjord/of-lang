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

## What you can ask now

**Do the rules behave as intended?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang test
✓ lendingAReferenceBook   rejected by referenceBookIsNotLent, as expected
1 passed, 0 failed
```

**Which rules aren't tested yet?**

<!-- snippet: skip, a planned command that the tool does not have yet -->
```console
$ of-lang test --coverage
referenceBookIsNotLent        broken by 1 test, passed by none
memberHoldsAtMostThreeLoans   no tests
memberHasBorrowedBook         no tests
```

Next: [Ask a Question](10-ask-a-question.md).

More about this: [tests](../../language/reference/test.md) and
[derived terms](../../language/reference/test.md#derived-terms) in the
reference.
