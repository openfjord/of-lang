---
name: write-of-lang
description: >
  Write of-lang that the tool accepts and that reads well: definitions
  (kinds, links, value types, rules, actions, actors, docs), facts and
  tests, in the syntax of the installed version of of-lang, which the tool
  itself serves with `of-lang docs`. Then check it, fix each problem by the
  rule it names, and test until every rule is covered. Use when asked to
  add or change a definition, a rule, a fact or a test in an of-lang
  package; to fix the problems that `of-lang check` or `of-lang test`
  reports; or to write the tests of a package. specs-to-model and
  code-to-model use it to write what they propose.
---

# Write of-lang

This skill knows how to write of-lang. It does not decide what to model:
when the request is to model specs or code, use specs-to-model or
code-to-model, which decide what to write and use this skill to write it.

## Get the syntax from the tool

The installed `of-lang` knows the language of its own version. Ask it,
not your memory: the language changes between versions, and a key that
an older version took can be refused by a newer one.

```bash
of-lang docs                  # the list of pages
of-lang docs cheatsheet       # all of the syntax, on one page
of-lang docs constraint       # one page of the reference, the exact rules
of-lang docs none             # one page of the language by example
of-lang docs FL22             # one rule, by the id that a problem names
of-lang docs --find "same as" # each line of each page that holds a text
```

- Read `of-lang docs cheatsheet` before you write anything in a session.
- Before you use a statement or a key for the first time, read its page
  of the reference. The cheat sheet shows the form; the reference tells
  what it means and the rules it must follow.
- For a pattern you have not written before, such as a nested `none`
  with a comparison of fields, find the page of the language by example
  that shows it (`of-lang docs --find`), and follow it.
- If `of-lang docs` is unknown, the tool is older than this skill. Tell
  the user to upgrade of-lang; until then, read the language's pages at
  https://lang.openfjord.io/, and say that they may not match the
  installed version.

## Learn the package first

In the package's folder, before you change it:

```bash
of-lang pkg info          # what it defines, exports and uses
of-lang explain --tree    # its kinds, and which extend which
of-lang explain --rules   # its rules and link counts
```

and `of-lang explain <Name>` for each definition you will touch. Read the
package's README, and the files you will change. Write in the style the
package already has: its file layout, its words, its forms.

## The loop

Work in small steps. After each step:

1. `of-lang check`. Each problem names a rule, such as `FL22`. Read it
   with `of-lang docs <rule>`, fix what the rule asks, and check again.
   A warning is a problem too, unless it is about a `future` statement
   that is meant to be incomplete.
2. `of-lang test --coverage`, once there are rules. Every test passes,
   and every rule that you wrote has a test that covers it.

Never loosen a rule, a count or a test to make a check pass, unless the
request says that the rule is wrong. Never add `future: true` to hide a
problem.

## How to write it

### Knowledge, not data

**Add knowledge, not data.** Each addition must let a reader, a rule or
a test know something about the domain that they could not know before:
what a thing is, how things relate, what must hold, what follows from
what. Data from which nothing can be learned does not belong in a
package:

- a field that nothing in the domain uses or asks about
- a kind that only copies the columns of a table, the fields of a form
  or the properties of a class, with no meaning of its own
- a list of particular things: those are facts, in `docs/examples/` or
  `tests/`, and only as many as a case needs
- a doc that repeats what the definitions already say
- a value type with no form, range or values of its own

Before you add something, say in one line what it lets someone know. If
you cannot, leave it out.

**No orphans, unless marked `future`.** An orphan is a definition that
nothing connects to the rest of the package: a kind that no link, union,
`extends`, rule or action names; a value type that no field uses; an
actor that no action or link names; a doc that no definition lists and no
acceptance test covers. Alone, it says nothing the package can use, and
`of-lang check` refuses it (PK21). The one way to keep an orphan is as a
placeholder with `future: true`, for what the package will connect
later. A name that the package exports for other packages is connected
through them, and is not an orphan. Tests and facts do not connect a
definition: they check knowledge, they add none.

### Names and words

- Kinds, value types, actors and docs are UpperCamelCase. Links, rules
  and actions are lowerCamelCase, of two words or more.
- Use the words of the domain, as the request or the specs give them.
  Do not invent a term. A name says what the thing is, not how it is
  stored.
- Every `definition`, `reads`, `says`, `message` and doc is written in
  ASD-STE100 Simplified Technical English: short sentences, one meaning
  for each word, active voice.
- **A definition never explains a word with the word itself.** "Day: a
  day in the calendar", "Run: one run of an application" and "VeganDish:
  a dish suitable for vegans" tell nothing to a reader, or an agent, who
  does not know the word. Open with what sort of thing it is (the kind it
  extends, or a plainer word), then say what sets it apart: "VeganDish: a
  dish made only from ingredients that come from plants." The same holds
  for a synonym that says no more ("Run: one execution of an
  application"), and for two words defined by each other. The tool cannot
  see this; read each definition as someone who does not know the word.
- Write definitions, rules and messages positively where you can: "Every
  ingredient of a vegan dish comes from plants", not "a nut-free dish must
  not contain nuts".
- A kind's `examples` and `notExamples` help a reader tell it apart: a
  `notExamples` names what the kind is easily mistaken for, as a real
  thing ("the margherita, which the menu sells as vegetarian"), not as a
  negation.
- A `message` names the things of the match (`{$service}`, or a field of
  one: `{$service.status}`) and says what
  is wrong in the domain's words.

### Files and imports

- A file holds definitions that are used together. A new topic is a new
  file.
- A file imports each name that it uses and does not define, and no
  other. Import from the file that defines the name.
- **Never a circle of files**: two files never import from each other,
  directly or through other files (`of-lang docs FL22`). When two files
  need each other, move what they share into one of them, or into a third
  file that both import.
- Across packages, import only what the other package exports, and only
  what you need.
- Every package has a README that says what the package holds.

### Definitions

- State a count on a kind's `links` for each link whose number matters:
  `exactly 1`, `at least 1`, `none`.
- Give a kind an `id` when its things have a natural name, built from
  fields or exactly-1 links.
- Use a value type for a value with a form or a range, and name it in
  every field that holds such a value.
- Prefer a union (`oneOf` on a kind) over a field that says which sort a
  thing is.
- **People: an actor or a kind?** Ask whether they act directly on the
  things in the package. If they do, they must be an `Actor`, never only
  a kind, and the actions they do name them. If they do not, and the
  package only describes them, they are a `Kind`: a customer whose orders a shop records, an author of
  a book that a library lends. When people act through someone else, such
  as a member for whom a librarian records a loan, the one who does the
  action is the actor (the librarian), and the one it is done for is a
  kind (the member). The same people can be both, in two packages: an
  actor where they act, a kind where they are described.
- **People who act and have a record** are an actor and a kind, in one
  package: the actor (`Shopper`) does the actions; the kind (`Customer`)
  holds the facts, their fields and the links of other things to them;
  and a link of the actor (`Shopper signsInAs Customer`, `exactly 1`)
  says whose record it is. An actor has no fields and no fact links to it
  (`of-lang docs AT4`), so never give the actor the record's facts, and
  never name the kind in `actors`. `of-lang docs actor` shows the
  pattern.
- Use `extends`, `under`, `chains` and `inverse` for what is always true
  of every thing or link, and a rule for the rest.

### Rules

- A rule's `says` is one sentence of the domain, with no `$` words.
- A **limit**, such as a maximum count, size or amount, is a constraint
  rule. Test it with an `AcceptanceTest` that names the rule in `covers`,
  never with a test that piles up facts to cross the limit.
- Keep each rule to one statement of the domain. Two conditions that the
  domain states apart are two rules.

### Tests

- For each constraint rule that is not a limit: a `Test` whose facts break
  it, with the rule under `rejected`, and a `Test` whose facts are close
  but accepted, with `expect: {}`.
- For each derivative rule: a `Test` with what it derives under
  `derived`, and, where a near case must not derive, under `notDerived`.
- For `extends`, `under`, `chains` and `inverse` that matter: a test of
  terms, with no facts.
- For each doc and each action: an `AcceptanceTest` whose `covers` names
  it, with `given`, `when` and `then`.
- Each test has only the facts it needs: it runs with only its own facts.

### Facts

- Files of facts in `docs/examples/` describe particular cases. A file whose
  facts break a rule on purpose is one that the rules reject, and its
  name says so.

## Report

Say what you wrote and where (file and name), the output of the last
`of-lang check` and `of-lang test --coverage`, and every problem that you
could not fix, with its rule and why.
