---
title: Write a Constraint — The of-lang tutorial
---

# Write a Constraint

> Step 7 of [the tutorial](README.md).

For rules beyond counts, write a **Rule** with `type: constraint`: a pattern
where every match is a violation. Rules have two types, and the other one
comes in the next step.

## Rule 1: a reference book is never lent

```yaml
# defs/library.of.yaml
referenceBookIsNotLent:
  is: Rule
  type: constraint
  says: A reference book must not be lent, because it stays in the building.
  match:
    - kind: { name: ReferenceBook, as: $book }
    - kind: { name: Loan, as: $loan }
    - link: lentBook
      from: $loan
      to:   $book
  message: "{$book} is a reference book, so {$loan} must not lend it."
```

`$book` and `$loan` are placeholders that the checker fills with every real
fact. All the lines under `match` must hold together. `message` is what the
user sees.

## Rule 2: a member holds at most three loans

Use `filter` to narrow down the matches:

<!-- snippet: skip, the first version of the rule, which Rule 3 replaces -->
```yaml
# defs/library.of.yaml
memberHoldsAtMostThreeLoans:
  is: Rule
  type: constraint
  says: A member must not hold more than three loans at once.
  match:
    - kind: { name: Member, as: $member }
  filter:
    - count:
        match:
          - link: borrowedBy
            from: Loan
            to:   $member
      is above:
        value: 3
  message: "{$member} holds more than three loans."
```

Writing a Kind name (`Loan`) instead of a placeholder means "any Loan".

## Rule 3: exceptions

`unless` excuses a match. Premium members aren't held to the three-loan
limit, so Rule 2 gains an `unless`, and its `says` and `message` change to
match:

```yaml
# defs/library.of.yaml
memberHoldsAtMostThreeLoans:
  is: Rule
  type: constraint
  says: A member must not hold more than three loans at once, unless they are a premium member.
  match:
    - kind: { name: Member, as: $member }
  filter:
    - count:
        match:
          - link: borrowedBy
            from: Loan
            to:   $member
      is above:
        value: 3
  unless:
    - node: $member
      is a: PremiumMember
  message: "{$member} holds more than three loans and is not a premium member."
```

The checker reads it in order: find every member (`match`), keep those with
more than three loans (`filter`), drop the premium members (`unless`). Each
member left is a violation.

Other conditions you can use in `filter` and `unless`:

- `none` / `at least one`: a pattern is absent or present.
- `count`: with `is above` or `does not equal`.
- `node` + `field`: with `equals`, `does not equal`, `is one of`, `is set`.
- `is a`: membership in a Kind.
- `any of`: one of several conditions holds.

## Rule 4: following a link through many steps

Adding `directly or indirectly: true` to a link in a pattern follows it any number of
steps, not just one. This is how you catch a loop. Say books in a series
point to the book they follow:

```yaml
# defs/library.of.yaml
sequelOf:
  is: Link
  from: Book
  to: Book
  reads: "{from} is a sequel of {to}"
  definition: The book in the same series that this book follows.
```

A book must never end up, through a chain of sequels, as a sequel of itself:

```yaml
# defs/library.of.yaml
sequelsDoNotLoop:
  is: Rule
  type: constraint
  says: A book must not be a sequel of itself, directly or through other books.
  match:
    - kind: { name: Book, as: $book }
    - link: sequelOf
      from: $book
      to:   $book
      directly or indirectly: true
  message: "{$book} is, through its sequels, a sequel of itself."
```

Without `directly or indirectly: true`, the pattern only finds a book that names itself
directly. With it, the pattern also finds A → B → C → A.

## What you can ask now

**Which rules does the model enforce?**

```console
$ of-lang explain --rules
referenceBookIsNotLent        A reference book must not be lent, because it stays in the building.
memberHoldsAtMostThreeLoans   A member must not hold more than three loans at once, unless they are a premium member.
sequelsDoNotLoop              A book must not be a sequel of itself, directly or through other books.
Loan: lentBook                exactly 1
Loan: borrowedBy              exactly 1
```

**What's wrong with a file that lends the atlas?**

```console
$ of-lang run docs/examples/atlas-lent.of.yaml
derived:
  nothing
rejected:
  referenceBookIsNotLent: book/atlas is a reference book, so loan/2 must not lend it.
```

The file is [`docs/examples/atlas-lent.of.yaml`](steps/step-07/docs/examples/atlas-lent.of.yaml)
in the package of this step.

**What does a rule of the language say?**

When `of-lang check` finds a problem, it names the rule of the language that
the problem breaks, such as `CN5`. The tool knows the rules of its own
version. Ask it for one:

```console
$ of-lang docs CN5
CN5, in constraint: Rules

- **CN5.** Conditions MUST write a variable alone (`$service`). A message
  MUST write `{$variable}` or `{$variable.field}`. Every variable that they
  use MUST have a kind item.
```

`of-lang docs` with no name lists the pages that the tool knows: the cheat
sheet, the reference and the language by example. `of-lang docs constraint`
shows the page about constraint rules, and `of-lang docs --find unless` finds
each line that holds `unless`.

Next: [Infer with a Derivative](08-infer-with-a-derivative.md).

More about this: [constraint rules](../../language/reference/constraint.md) in the
reference.
