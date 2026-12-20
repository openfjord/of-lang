---
name: specs-to-model
description: >
  Turn a project's specs (product docs, architecture docs, requirements, user
  stories, decision records) into an of-lang model: find what the specs say
  that the model does not, propose the kinds, links, fields, value types,
  rules, docs and tests that would say it, each in a product package (the
  what) or an architecture package (the how), never mixed, and after an
  explicit yes write them and check them with of-lang. Use when asked to
  model a spec, a requirement, a user story or a decision; to bring an
  of-lang model up to date with the specs; to find where the model and the
  specs disagree; or to check that a requirement is reflected in the model.
---

# From specs to model

This skill writes an of-lang model from a project's specs: the documents
that say what the system must do and how it is built. The model is derived
from the specs, never the other way. The specs are authoritative: where the
model differs from them, the model is wrong.

The sibling skill `code-to-model` writes the model from existing code,
where there are no specs to start from.

Read the project's own instructions first (`AGENTS.md`, `CLAUDE.md`,
`CONTRIBUTING.md`, the README of the model). Where they differ from this
skill, they win.

## The rules of this skill

### Product packages say what; architecture packages say how

This is the first rule, and it decides where every statement goes.

- **Every package of the model is either product-oriented or
  architecture-oriented, never both.** The test is **who encounters it.**
- A **product package** captures the **domain and its subdomains**. It is
  all about the **what**: the things of the domain, how they relate, what
  is allowed and refused, who does what, and what users see happen. Its
  words are the domain's words, as the specs use them. The
  product packages follow the subdomains: a subdomain is in one package,
  and a package boundary is never drawn along a technical line, such as a
  layer, a component or a store. Anything users experience is product, however
  technical: file formats they write, command-line behavior, identifiers,
  API rules. A product package never names a component, a service, an API
  between parts of the system, a technology, a deployment, or anything else
  about how the system is built.
- An **architecture package** is about the **how**: components, their
  responsibilities, the APIs between them, where each runs, and how the
  product's things are stored and processed.
- **The dependency goes one way, always.** Architecture packages depend on
  product packages, never the other way around. A product package does
  not import a name from an architecture package, and no link in a
  product package ends at an architecture kind. There is no exception: if
  the product seems to need the how, the what is missing a statement, or
  the statement is about the how and belongs in architecture.
- A definition that mixes the two is **split**: the what stays in the
  product package, and the how moves to an architecture package. It is not
  filed under whichever part is larger.
- If a model that exists has no architecture package, a statement about
  the how waits for one. Propose the package; do not put the statement in
  a product package for now.

### The default layout

Unless the project already has a layout, or the user asks for another,
the model is one **meta package** that embeds a package for the domain, a
package for each subdomain, a package for the shared keys, and a package
for the architecture:

```
<system>/                  # @<scope>/<system>: the meta package
  package.of.yaml          # dependsOn names each package in packages/
  README.md
  packages/
    <domain>/              # @<scope>/<domain>: the domain (product)
    <subdomain>/           # @<scope>/<subdomain>: one for each subdomain (product)
    keys/                  # @<scope>/keys: the shared keys (product)
    architecture/          # @<scope>/architecture: the how
```

- The **meta package** gathers the system, and defines nothing of its
  own. It does not join its packages: it is no place for a link or a rule
  between them. The one exception is a meta package that is the **facade**
  of its packages: they are internal, never used on their own, and other
  packages use only the meta package. Only then may it hold what joins
  them.
- The **domain package** is the master domain, and the stitcher of the
  subdomains. It depends on them, and adds what joins them: the links and
  rules between their kinds, and what the domain as a whole says. It may
  use the keys package too. It does not define the subdomains' things for
  them.
- Each **subdomain package** holds one subdomain, and adds its own things.
  It depends on nothing above it: not on its parent, and not on a
  sibling. It may use the keys package.
- The **keys package** is at the bottom. It holds the **shared keys**
  only, the identifiers that several subdomains carry, such as the id of
  a user ("Shared keys, own terms" below). It depends on no package.
- The **architecture package** holds the how. It depends on the product
  packages; no product package depends on it.
- A domain with no subdomains has only the domain package and the
  architecture package. A domain with no key that two subdomains share
  has no keys package.
- Every package sits side by side in `packages/`, whatever its place in
  the tree. The tree is in `dependsOn`, not in the folders.

A model that exists with another layout keeps it. Report how it differs
from this one; restructuring it is a proposal of its own.

### A tree of packages

In short: **a tree is good. Keep horizontal lines, the dependencies
between siblings, to a minimum. Keep the tree at a reasonable depth.
Never a circular dependency.**

**No circular dependencies, ever**, at any length: not between packages,
and not between the files of one package. `of-lang check` refuses both:
a circle of packages (PK10) and a circle of files (FL22). Two files that
need each other, directly or through other files, are one file, or share
something that belongs in a third. A circle that is there already is a
fault to fix before anything else. Every
choice below, the exceptions too, must keep the graph free of circles.

Ideally, the packages form a **tree**, and **dependencies point down**
it. The domain package is the root. A parent depends on its subdomains;
a subdomain never depends on its parent. Subdomains add things, and the
parent stitches them together: if a subdomain also depended on its
parent, the two would be a circle. A subdomain with subdomains of its own
is a branch: it depends on them, and stitches them. **The leaves are not
aware of each other**, nor of their parent. The keys package is under the
tree: any product package may use it, and it uses none. The architecture
package is outside the tree; it depends on the product packages it needs.

In reality, a tree is not always possible. The aim is then to keep the
dependencies between subdomains as few as possible, by making the master
domain, the domain package, the stitcher: what joins the subdomains is in
it, so that they need nothing from each other. That works in many
domains, but not in all. Where it does not, a dependency between
subdomains is accepted, kept small, and reported.

Keep the tree at a reasonable depth. Add a level only where a subdomain
truly holds subdomains of its own. Each level is one more package that
stitches the ones beneath it, and one more place to look for a term. A
chain of packages that each have one child is too deep: merge it.

#### Shared keys, own terms

Subdomains share **keys**, not definitions. The same user id, for
example, is carried by the orders, the billing and the support
subdomains. So:

- The keys package defines the shared key: a value type, such as
  `UserId`, with its form. It holds nothing else: no kinds, no links, no
  rules about the things that carry the key.
- **Each key has an owner**: the one subdomain that issues it, such as
  the accounts subdomain for `UserId`. The key's definition names its
  owner. The owner's own kind is identified by the key; every other
  subdomain only carries it, and never issues one. A key with no owner,
  or with two, is a gap: ask.
- **Each subdomain defines what a user is in its own terms**, as a kind of
  its own (a customer, a payer, a requester), with the fields, links and
  rules that it needs, and a field of the shared key. It assumes nothing
  about how another subdomain defines a user. Its id form is its own too,
  such as `customer/{user}` and `payer/{user}`.
- That kind is the subdomain's **record** of the user. Where the user also
  acts directly in the subdomain, the subdomain has an actor too (a
  shopper, a requester), which does its actions and links to the record
  (`signsInAs`, `exactly 1`), as `write-of-lang` describes. The actor
  never carries the key or the facts: the record does.
- Two subdomains' things are the same user when they carry the same key.
  Neither needs a link to the other's kind to say so. Where the domain
  needs to say more about them together, the parent says it: it depends
  on both. That includes that a carried key is one the owner issued: a
  rule in the parent of the owner and the carrier.
- Do not make one definition of a user for all the subdomains to use or
  extend, in the keys package or anywhere else. That makes every
  subdomain take on every other's idea of a user.

The shape of the graph shows how well the packages follow the real
domain. When it is a tree, they follow it. When it looks like a mess, the
packages are probably not aligned to the actual subdomains.

Signs of a bad split:

- a subdomain package depends on a sibling, or on a package in another
  branch
- two subdomain packages use many names from each other
- a circle, of packages or of files: never allowed
- a subdomain depends on its parent, or on any package above it: that
  is a circle waiting to happen
- the keys package holds more than keys, or depends on a package
- the tree is deeper than the domain is: a branch with only one child, or
  a chain of such branches
- a product package depends on an architecture package: this is never
  allowed, whatever the shape
- one leaf is used by most of the others: what they use may be a key,
  for the keys package, or a join, for their parent
- many links, or many imported names, between the same two packages

When two leaves must relate, keep them apart, in this order of choice:

1. **Share a key, not a kind**: put the shared key in the keys package,
   and let each leaf keep its own kind that carries it.
2. **Let the parent join them**: the parent depends on both leaves, so a
   link or a rule between their kinds belongs in the parent.
3. **Merge the two leaves**, if they cannot be kept apart: they are one
   subdomain.
4. When none of these works, let one leaf depend on the other. This is
   expected in some domains: keep it to the fewest names, and report it.
   It goes one way only: if the other leaf would then need this one too,
   the two are one subdomain; merge them.

Do not join the two leaves in the meta package, unless it is their facade,
as the default layout says.

These choices are for two product packages. Between product and
architecture there is no choice to make: the architecture package depends
on the product package.

All of these are proposals. Never hide a connection to make the graph look
clean, such as by copying a kind into a second package or by dropping a
link that the domain needs.

### Two things to measure

Two things show whether the split is good. Both should be few, and both
are measured before and after each change:

1. **The links between packages.** A link whose two ends are kinds of
   different packages crosses a boundary. Many links between the same two
   packages mean that the two are one subdomain, or that the boundary is
   in the wrong place.
2. **The imports, across packages and within packages.**
   - **Across packages** (`pkg:` imports): each name that a package
     imports from another is a dependency on it. A parent imports from
     its subdomains, and any product package from the keys package; each
     only what it needs. A subdomain imports nothing from above it.
   - **Within a package** (`file:` imports): the files of a package are
     split the same way. Definitions that are used together belong in one
     file. Many imports between files mean that the files are split
     badly. Files that import from each other in a circle are refused
     (FL22).

To measure both, run the script `scripts/package_graph.py` at the root of
this plugin (two folders above this skill's folder) on the model's folder:

```bash
uv run <plugin>/scripts/package_graph.py <model-folder> --architecture <package> --keys <package>
```

It reports the links between each pair of packages, the names each package
imports from each other package, the names imported between the files of
each package, every circle of packages or of files (each one a fault),
the depth of the tree, and, for
each package named with `--architecture` (repeat it for each), every
product package that depends on it. A package named with `--keys` is left
out of the depth, since it sits under the tree, and the script lists each
package it depends on (it must depend on none). `--json`
gives the same as JSON. It only counts; judging the shape is your work.
`of-lang ui` draws the same graph: one arrow between two packages counts
the links between them.

### The other rules

- **Add knowledge, not data.** Each addition must let a reader, a rule or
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

- **A definition never explains a word with the word itself.** It opens
  with what sort of thing it is, then says what sets it apart, as
  `write-of-lang` describes. When you review a model, read each
  definition as someone who does not know the word; the tool cannot see
  this.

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
- **Propose before you write.** Do not add a kind, link, field, value type,
  rule, action, actor, doc or test that the model does not have until the
  user says yes to the list of additions. A broad request such as "model the
  specs" or "add what's missing" is not that yes. Changes to definitions that
  exist are proposed the same way.
- **Do not invent.** Every statement in the model comes from a sentence in
  the specs. When the specs are silent, vague or contradict each other, the
  gap is a question for the user, or a change to the specs. It is never
  filled in the model by a guess.
- **Do not change the specs to fit the model.** If writing the model shows
  that a spec is wrong or incomplete, say so and propose the change to the
  spec. Make it only when the user agrees.
- **Restate, do not point.** Definitions and docs say the thing itself, so
  that the model can be read without the specs. A link to a spec is allowed
  but is never the only place a meaning is given. The model does not refer
  to tasks, tickets or change requests: they go stale, and the model must
  not.
- **Not everything belongs in the model.** Choices that the model cannot
  express (a language, a toolchain, a library) bind the code directly.
  Leave them in the specs, and do not force them into an architecture
  package.

## Steps

### 1. Fix the scope

Agree on what is being modeled: one requirement document, one spec doc, a
set of user stories, one decision record, or all of the specs. If the
requirements have numbered statements, they are the checklist. For anything
larger, work one area at a time.

Find the specs and the model. If the project does not make clear which
documents are the specs, which of them are product and which architecture,
or which of-lang package is the model, ask. If there is no model yet, the
new one has the default layout, with the domain, the subdomains and their
names in the proposal of step 5.

### 2. Learn the model as it is

Before you read the specs closely, know what the model already says:

- Read the README of the model's package, and of each package it embeds
  under `packages/`. They say which package holds what.
- Sort the packages into product and architecture. If a package mixes the
  two, or a product package depends on an architecture package, report it.
  Fixing it is a proposal of its own.
- Name the domain and the subdomain that each product package captures. A
  subdomain that the specs describe but no package captures, or that is
  spread over two packages, is reported the same way.
- Measure the links between packages and the imports as they are, as
  "Two things to measure" says, so that the report can compare them with
  the measures after the change.
- Run, in the model's folder:

  ```bash
  of-lang pkg info
  of-lang explain --tree
  of-lang explain --rules
  ```

  and `of-lang explain <Kind>` for each kind the scope touches.
- For the syntax, follow the `write-of-lang` skill: the installed tool
  serves the language of its own version with `of-lang docs`.

### 3. Read the specs and pull out statements

Read the specs in scope, and the glossary or definitions for each term they
use. Make a list of statements, one sentence each, with the file and the
heading it comes from. Mark each one **product** (the what) or
**architecture** (the how), by the test of who encounters it. If a spec
mixes the two, or is filed with the wrong part, report it as a spec
problem; do not move the statement to make up for it. Then sort each
statement with this table:

| The spec says | In of-lang |
|---|---|
| A thing the user or the system deals with, with a name in the glossary or definitions | a `Kind`, with `definition`, `examples` and `notExamples` |
| "an X is a Y", "every X is a Y" | `extends` |
| "an X is either a Y or a Z" | a union: `oneOf` |
| How a thing is named or addressed | `id` on the kind |
| A property of a thing | a field |
| The allowed values of a property: a format, a range, a list | a `ValueType`, or `enum` on the field |
| A relation between two things of one subdomain | a `Link`, with `reads`, and a count on the kind (`exactly 1`, `at least 1`, …) |
| A relation to a thing of another subdomain, such as "the user who placed the order" | a field of a shared key, a `ValueType` of the keys package; not a link |
| "if X relates to Y and Y to Z, X relates to Z" | `chains: true` |
| "every X-to-Y is also an X-to-Y of a wider sort" | `under` |
| "must", "must not", "only", "never" about a combination of things | a constraint `Rule` |
| A limit: a maximum count, size or amount | a constraint `Rule`, named in the `covers` of an acceptance test |
| "therefore", "is considered", "becomes" | a derivative `Rule` |
| A persona or a role that acts directly on the things the model holds | an `Actor`, never only a `Kind`; when the model also keeps facts about them, a `Kind` for their record too, which the actor links to |
| People the model only describes, who do not act on its things | a `Kind` |
| Something a persona does to a thing | an `Action`, with its `target` and `actors` |
| A process, a sequence over time, a behavior that rules cannot check | a doc (`.of.md`) in `defs/`, next to the definitions it tells about, and acceptance tests that cover it |
| A user story or a scenario with a given, a when and a then | an `AcceptanceTest` |
| A component, its responsibility, an API between components, where it runs | an architecture package: kinds, links and rules of their own |
| A technology choice, a toolchain, a coding rule | not modeled: it binds the code directly |

The table gives the construct. The product or architecture mark gives the
package. The same construct, a `Kind` for example, is a product kind or an
architecture kind depending on the statement it comes from.

A statement can give more than one row. A statement that fits none is
listed as "not modeled", with the reason.

### 4. Compare with the model

For each statement, find what the model already says and mark it:

- **holds**: the model says it. Name the definition.
- **differs**: the model says something else. The spec wins; propose the
  change.
- **missing**: the model does not say it. Propose the addition.
- **not modeled**: it does not belong in the model, with the reason.
- **misplaced**: the model says it, but in the wrong sort of package: a how
  in a product package, or a what that only an architecture package says.
  Propose the move.

Also look the other way: a definition in scope that no spec supports is
either restated from a spec you have not read, or wrong. Ask.

### 5. Propose, and wait for a yes

Show the user one list, grouped by package and file, with the product
packages first and each package marked product or architecture:

- each addition and each change, with its name, its kind of statement
  (Kind, Link, Rule, …), one line on what it says and what it
  lets a reader or a rule know, and the spec it comes
  from
- the tests that go with it (step 7)
- the links between packages and the imports that the change adds
- the questions: every gap or contradiction in the specs that blocks a
  statement, and the statements that wait on them

Write nothing until the user says yes. The user may say yes to part of the
list; write only that part.

### 6. Write the model

- **Place it.** A product statement goes in the product package of its
  subdomain, and an architecture statement in an architecture package. A
  statement of a subdomain that no package captures yet waits for a new
  package, which is in the proposal. Within that, put each
  definition in the package and the `defs/` file where its neighbors are.
  A new package or a new file is an addition, and is in the proposal.
- **Keep the product words in product packages.** A product definition,
  doc or acceptance test does not mention the parts of the system, the
  interfaces between them, or technologies. An interface that users call,
  such as the public functions of a library, is product. An acceptance test in a product package tells what the
  user does and sees, not which part of the system does the work.
- **Write it with the `write-of-lang` skill**: the syntax, the names, the
  words, the imports and the loop of check and test are there. The words
  come from the specs, and from their glossary if they have one. Do not
  invent a term the specs do not use.
- A **doc** is a Markdown file in `defs/` whose name ends in `.of.md`, next
  to the definitions it tells about, with no front matter. A `##` heading
  in Title Case names its section: `## Loan Periods` gives `LoanPeriods`,
  which a kind or an action lists in `docs`. The name is unique in its
  doc. Write other headings in plain words, which give no name. It tells what rules cannot: processes, names, sequences. It
  states the design as it is, never as a change from an earlier one.

### 7. Write the tests

Write the tests that `write-of-lang` asks for: a test for each rule, each
limit, each doc and each action. Take the `given`, `when` and `then` of
each acceptance test from the spec's scenario, and the facts of each test
from the spec's examples where it gives them.

### 8. Check

In the model's folder:

```bash
of-lang check
of-lang test --coverage
```

and `of-lang -C packages/<name> test` for each embedded package that
changed. All must pass. In the coverage, every rule in scope has a test,
and every doc and action in scope has an acceptance test. When a check
fails, fix the model; do not loosen a rule or a test to make it pass unless
the spec says so.

Then measure the links between packages and the imports, as "Two things
to measure" says, and compare them with the measures from before the
change. If they grew, or the graph shows the signs of a bad split,
propose the fix of the boundaries; do not make it without a yes.

### 9. Report

Give the user a table: each statement from step 3, its mark from step 4,
and the definitions and tests that now say it. For a requirement document
with numbered statements, give one row for each, and say whether every one
is now reflected and checked. What the project does with the requirement
next (closing it, archiving it) is the user's decision.

Then give the two measures, before and after the change: the links
between each pair of packages, and the names imported across packages and
within each package. Name any departure from the tree.
