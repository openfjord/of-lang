---
name: code-to-model
description: >
  Turn an existing codebase into an of-lang model that says what the code
  does, each statement in a product package (the what) or an architecture
  package (the how), never mixed. Read the code, pull out what it accepts,
  refuses, stores, computes and exposes, propose the kinds, links, fields,
  value types, rules, docs and tests that would say it, with the code each
  one comes from, and after an explicit yes write them and check them with
  of-lang. Use when asked to model, reverse-engineer or write an of-lang
  model of existing code, or to find what a codebase does that its model
  does not say.
---

# From code to model

This skill writes an of-lang model for code that exists already. The code
is the **evidence**, not the truth: once the model is written and accepted,
the model is the source of truth, and the code is what must follow it.

The sibling skill `specs-to-model` writes the model from specs. When the
project has specs for the part in scope, use that skill. Use this one where
there are no specs, or to find what the code does that the specs and the
model leave out.

Read the project's own instructions first (`AGENTS.md`, `CLAUDE.md`,
`CONTRIBUTING.md`, the README of the model, if there is one). Where they
differ from this skill, they win.

## The rules of this skill

### Product packages say what; architecture packages say how

This is the first rule, and it decides where every statement goes.

- **Every package of the model is either product-oriented or
  architecture-oriented, never both.** The test is **who encounters it.**
- A **product package** captures the **domain and its subdomains**. It is
  all about the **what**: the things of the domain, how they relate, what
  is allowed and refused, who does what, and what users see happen. Its
  words are the domain's words, as users meet them. The product packages
  follow the subdomains: a subdomain is in one package, and a package
  boundary is never drawn along a technical line. The code's own split
  (its modules, services, layers and stores) is evidence for the
  architecture packages, not for the product packages; a subdomain often
  runs across several modules, and one module often serves several
  subdomains. A product package never names a module, a component, an
  internal interface, a technology or where the code runs.
- In code, the what shows in the **surface**: whatever the code's users
  touch. Find out first who the users are, since that depends on the
  code. They may be people at a screen, developers who call a library,
  other systems that send it messages or files, or operators who
  configure it. The surface is then the screens and what they show, the
  commands and their options, the public functions and types of a
  library, the operations of a network interface, the messages and events
  it sends and takes, the files and formats it reads and writes, its
  settings, and the errors that users get.
- An **architecture package** is about the **how**: the parts the code is
  split into (modules, libraries, processes, services, whatever the code
  has), their responsibilities, the interfaces between them, where each
  runs, and how the product's things are kept and processed.
- **The dependency goes one way, always.** Architecture packages depend on
  product packages, never the other way around. A product package does
  not import a name from an architecture package, and no link in a
  product package ends at an architecture kind. There is no exception: if
  the product seems to need the how, the what is missing a statement, or
  the statement is about the how and belongs in architecture.
- One piece of code often holds both: a function that checks what users
  give it and then saves it. **Split it**: the check is product, the way
  it is saved is architecture.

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
  user says yes to the list of additions. A broad request such as "model
  the code" is not that yes. Changes to definitions that exist are proposed
  the same way.
- **Every statement has evidence.** Each one names the file and the lines
  that it comes from. A statement with no code behind it is not written.
- **Model the intent, not the accident.** Code holds bugs, gaps and
  leftovers. When the code is inconsistent (a check in one path and not in
  another, two limits for the same thing, dead code), do not write either
  form into the model. Ask the user which is meant. The answer goes in the
  model, and the code that differs is reported as a fault in the code.
- **Model the domain, not the plumbing.** Framework glue, retries, caching,
  logging, serialization and dependency injection are not in the model.
  A behavior that users notice (a retry they can configure, a cache they
  can clear) is; then it is product.
- **Specs win where they exist.** If the project's specs say something
  about the part in scope and the code does otherwise, the model follows
  the spec, and the difference is reported as a fault in the code.
- **Not everything belongs in the model.** The language, the toolchain and
  the libraries of the code bind the code directly. They are not modeled.
- **Respect the project's exclusions.** Skip what the project says not to
  read, such as archived code, vendored code and generated code.

## Steps

### 1. Fix the scope

Agree on what is being modeled: the whole codebase, one part of it, or one
feature. Agree on who its users are, if the code does not make it clear.
Agree on where the model goes: a model that exists, or a new one. A new
model has the default layout, with the domain, the subdomains and their
names in the proposal of step 6.

### 2. Survey the code

Before you read closely, find the shape of it:

- the languages, the build files, and the entry points, whatever form
  they take: a main function, screens, commands, the exported names of a
  library, handlers of requests, events or interrupts, scheduled work
- the parts: modules, libraries, processes or services, and how they call
  each other
- where the data is: types in memory, files, databases and their schemas,
  messages that go in and out
- the tests: they are the best record of what the code means to do
- how it is packaged and where it runs, if the code says so: build and
  release files, installers, deployment files (architecture)

For a large codebase, survey with subagents, one area each, and keep their
summaries, not their file dumps.

### 3. Learn the model as it is

If there is a model already, know what it says before you write to it. In
the model's folder, run `of-lang pkg info`, `of-lang explain --tree`,
`of-lang explain --rules`, and `of-lang explain <Kind>` for each kind the
scope touches. Sort its packages into product and architecture, and report
any that mixes the two. Name the subdomain that each product package
captures. Measure the links between packages and the imports as they
are, as "Two things to measure" says, so that the report can compare
them with the measures after the change. For the syntax, follow the `write-of-lang`
skill: the installed tool serves the language of its own version with
`of-lang docs`.

### 4. Pull out statements

Read the code in scope and write a list of statements, one sentence each,
with the file and lines each comes from. Mark each one **product** or
**architecture**, and give each product statement its subdomain. Code
seldom names its subdomains: find them from the things that change
together and the words users meet together, not from the folders. Of
two ways to split, prefer the one closer to a tree, with fewer
links and imports across packages. The
subdomains you find, and which package captures each, are part of the
proposal of step 6. Then sort each statement with this table:

| In the code | In of-lang |
|---|---|
| A type, record, table or resource that users create, name or see | a product `Kind` |
| A type, record or table that only the code uses to do its work | an architecture `Kind`, or nothing if it is plumbing |
| A subtype, an interface it satisfies, a tagged variant | `extends`, or a union with `oneOf` |
| How a thing is named, its key, its path or URL form | `id` on the kind |
| A field, a column, a property | a field |
| A format check, a regular expression, a range check, an enum | a `ValueType`, or `enum` on the field |
| A reference within one subdomain: a foreign key, a pointer, an id held in a field | a `Link`, with `reads` |
| A reference to a thing of another subdomain, such as a user id | a field of a shared key, a `ValueType` of the keys package; not a link |
| Not-null, unique, cardinality of a reference | the link's count on the kind |
| A check that refuses a combination, with an error users get | a constraint `Rule`; the error text is its `message` |
| A maximum count, size or amount | a constraint `Rule`, named in the `covers` of an acceptance test |
| A value computed from others, a status set from conditions | a derivative `Rule` |
| A role, a permission group: users who act directly on the things the model holds | an `Actor`, never only a `Kind`; when the model also keeps facts about them, a `Kind` for their record too, which the actor links to |
| People the code only records, who do not act on its things (a customer in an order, an author of a post) | a `Kind` |
| An operation that users start and that changes a thing: a command, a button, a public function, a request | an `Action`, with its `target` and `actors` |
| A sequence over time: a workflow, a state machine, a job | a doc (`.of.md`) in `defs/`, next to the definitions it tells about, with acceptance tests; states may be an `enum` |
| A test in the code that shows a behavior | a `Test` or an `AcceptanceTest` |
| A part of the code (a module, a library, a process, a service), its responsibility, the calls between parts, where each runs | an architecture package: kinds, links and rules of their own |
| The language, a library, a framework, plumbing | not modeled |

The table gives the construct. The product or architecture mark gives the
package. List the statements that fit no row as "not modeled", with the
reason, and the inconsistencies as questions.

### 5. Compare with the model

If there is a model already, mark each statement:

- **holds**: the model says it. Name the definition.
- **differs**: the model says something else. Do not change the model to
  match the code; ask whether the code or the model is wrong.
- **missing**: the model does not say it. Propose the addition.
- **misplaced**: the model says it, but in the wrong sort of package.
  Propose the move.

### 6. Propose, and wait for a yes

Show the user one list, grouped by package and file, product packages
first, each package marked product or architecture:

- each addition and each change, with its name, its kind of statement
  (Kind, Link, Rule, …), one line on what it says and what it
  lets a reader or a rule know, and its evidence
- the tests that go with it
- the links between packages and the imports that the split gives
- the questions: each inconsistency in the code, and each place where the
  code and the specs or the model disagree
- the faults found in the code, to fix after the model is accepted

Write nothing until the user says yes. The user may say yes to part of the
list; write only that part.

### 7. Write the model and its tests

Write as `specs-to-model` says in its steps 6 and 7: the placement and the
product words there, and the rest with the `write-of-lang` skill, with a
test for each rule, each doc, each action and each limit. In addition:

- Use the words that users see in the code's surface (command names,
  messages, docs) for product definitions, not the names of internal types.
  Where they differ, the user's word wins.
- Never write code names (class names, file paths, function names) in a
  product definition. Evidence belongs in the proposal and the report, not
  in the model.
- Take test facts and acceptance scenarios from the code's own tests where
  they show the behavior well.

### 8. Check

In the model's folder:

```bash
of-lang check
of-lang test --coverage
```

and `of-lang -C packages/<name> test` for each embedded package that
changed. All must pass. When a check fails, fix the model; do not loosen a
rule or a test to make it pass.

Then measure the links between packages and the imports, as "Two things
to measure" says, and compare them with the measures from before the
change. If they grew, or the graph shows the signs of a bad split,
propose the fix of the boundaries; do not make it without a yes.

### 9. Report

Give the user a table: each statement from step 4, its mark, its evidence,
and the definitions and tests that now say it. List apart:

- the two measures, before and after: the links between each pair of
  packages, and the names imported across packages and within each
  package, and any departure from the tree
- what was not modeled, and why
- the questions still open
- the faults in the code: each place where the code differs from the model
  as accepted. Fixing them is work on the code.
- the specs that the model implies but that the project does not have, if
  the project keeps specs. Writing them is the user's decision.
