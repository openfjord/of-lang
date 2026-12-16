---
title: Write Facts — The of-lang tutorial
---

# Write Facts

> Step 6 of [the tutorial](README.md).

A **Fact** is one particular thing. Each one names its Kind and fills in
fields and links. Put these in `docs/examples/busy-week.of.yaml`, and import the
names they use:

```yaml
# docs/examples/busy-week.of.yaml
import:
  - from: file:../../defs/library.of.yaml
    use: [Book, Member, Loan, lentBook, borrowedBy]

book/dune:
  is: Fact
  kind: Book
  fields:
    title: Dune
    isbn: "9780441013593"
    pages: 412

member/ana:
  is: Fact
  kind: Member
  fields:
    name: Ana

loan/1:
  is: Fact
  kind: Loan
  fields:
    due: 2026-12-15
  links:
    lentBook: book/dune
    borrowedBy: member/ana
```

A link can take a list when a thing has several of it:
`hasLoan: [loan/1, loan/2]`. The checker already confirms field types and
link counts.

## What you can ask now

**Are these facts valid?**

```console
$ of-lang run docs/examples/busy-week.of.yaml
derived:
  nothing
rejected:
  nothing
```

**What does this fact say?**

```console
$ of-lang why --facts docs/examples/busy-week.of.yaml loan/1
loan/1 is a Loan
  due: 2026-12-15
  loan/1 is for book/dune
  loan/1 is borrowed by member/ana
```

**What if a loan names no book?**

<!-- snippet: skip, the output for a copy of the file where loan/1 has no lentBook, and the file does not import it -->
```console
$ of-lang run docs/examples/busy-week.of.yaml
derived:
  nothing
rejected:
  Loan.lentBook: loan/1 is for a Book: a Loan needs exactly 1, and loan/1 has 0
```

Next: [Write a Constraint](07-write-a-constraint.md).

More about this: [facts](../../language/reference/fact.md) in the reference.
