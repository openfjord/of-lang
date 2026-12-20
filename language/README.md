---
title: The OpenFjord modeling language
---

# The OpenFjord modeling language

> This is the specification of the language that
> [the overview](../README.md) describes. For why the language is necessary,
> read [Why a model](../docs/why.md).

The language describes a domain, a part of a system, or a field of knowledge,
such as the parts of a software product. The description is
a set of statements. By default, the statements are in YAML files, which are
in git. The statements describe:

- the kinds of things in the product
- how these things link to each other
- what follows from those links
- what is not allowed.

Developers read and write the statements. Product people read the sentences and
pages that a tool generates from the same statements. The tool checks the
statements, derives what follows, and rejects what breaks a rule.

## Definitions and facts

The language keeps two things apart.

A **definition** tells what can exist, what follows and what is not allowed.
A kind, a link, a value type, a rule, an action and a doc are definitions. A rule is a
constraint, which rejects facts, or a derivative, which adds facts. Together, the definitions are the model.

A **fact** tells what does exist: one thing, with its kind, its fields and
its links. "A public service is a service that customers call" is a definition.
"Checkout is a public service, and it depends on the accounts service" is two facts.

A package is the single source of truth about what it describes: a domain,
a part of a system, or a field of knowledge. Its definitions hold what the
tool can check, its docs hold the rest, and its tests and acceptance tests
tell how each part is checked ([packages](reference/package.md)).

A package holds definitions. The only facts in a package are examples. A
file of facts in `docs/examples/` describes a particular case, and a test in
`tests/` holds its own facts, which show what the definitions derive and
reject. The facts of a real product are not in a package. They come from
the systems that run the product.

Thus, a change to a fact never changes the model, and one model can check
the facts of many products.

## How to read this

| If you want to | Read |
|---|---|
| learn the language one step at a time | [the tutorial](../docs/introduction/README.md) |
| find exactly how something works | [the reference](#reference), one page for each part of the language |
| see all of the language on one page | [the cheat sheet](cheatsheet.md) |
| run it | [the `of-lang` tool](../cli/README.md) |

Every example uses one small, fictional software product. Teams own
services, services depend on services and read tables, and tables hold data
classes. [examples/platform](../examples/platform/) holds the full
domain as one package, with the teams in a second package,
[examples/org](../examples/org/). [The tutorial](../docs/introduction/README.md)
uses a different example, a lending library.

## Conventions

The reference uses the words **MUST**, **MUST NOT**, **SHOULD**, **SHOULD
NOT** and **MAY** as RFC (Request for Comments) 2119 defines them:

- MUST and MUST NOT are requirements that the tool checks.
- SHOULD and SHOULD NOT are strong advice.
- MAY is a permission.

Each requirement has a code, such as **KD3** (rule 3 about kinds). A code
never changes and is never used again.
Thus, an error from the tool can identify the rule that it enforces.

## Principles

1. **One model, two readings.** Developers write and read objects. Product
   people read the sentences and examples that the tool generates from the same
   files.
2. **Constraints reject, derivatives derive.** A rule is one or the other:
   its `type` is `constraint` or `derivative`, and no rule does both. Only
   a derivative can give a thing a narrower kind. A link never changes the
   kind of a thing.
3. **Engineered like code.** The language uses the practices of code:
   packages, versions, namespaces, review, CI (continuous integration) and
   tests.
4. **Every change shows what it means.** A change shows what was stated, what
   follows, what no longer follows, what is rejected, and why.
5. **RDF is an export, not the source.** The tool generates RDF (Resource
   Description Framework), OWL (Web Ontology Language) and SHACL (Shapes
   Constraint Language) for exchange and for existing tools. Nobody writes
   them. The export does not translate each statement into one RDF item. It
   holds the same knowledge as the package and its dependencies, so it
   answers the same questions.
6. **All text is Simplified Technical English.** This specification follows
   ASD-STE100, the Simplified Technical English (STE) standard of ASD (the
   AeroSpace and Defence Industries Association of Europe). All free-form
   text in a package should follow it too. See [FL16](reference/files.md#free-form-text).
7. **YAML is the default form, not the language.** The language is the
   statements, their keys and their values. YAML is the default way to write
   them, and this specification shows them in YAML. A different form, such as
   JSON, can hold the same statements. Packages, the `defs/`, `docs/examples/` and
   `tests/` folders, files and imports are the same in every form. Only the syntax
   inside a file and the ending of its name change, and a package uses one
   form. The manifest is always YAML. The tool reads each form into the
   same model. A
   user interface is not a form. It edits packages: it changes the files of a
   package, in whichever form those files are.
8. **No prior knowledge.** A reader needs no knowledge of RDF or of
   ontologies to understand the language. This specification explains each
   idea in its own words, and does not compare the language with other
   standards.

## Vocabulary

| Word | Meaning |
|---|---|
| **package** | a versioned unit with one manifest, which lists its authors; the authors own everything in the package; its name can start with a namespace, as in npm (the Node.js package manager) |
| **statement** | one named item in a package; its `is:` key tells what it is |
| **definition** | a statement in `defs/`: a kind, a link, a value type, a rule, an action, an actor or a doc |
| **kind** | a kind of thing (service, table, data class); a kind can also be exactly one of a fixed list of kinds, with `oneOf` |
| **field** | a value of the thing itself (a name, a timeout); JSON Schema describes it |
| **value type** | a named, reusable description of a field's value |
| **link** | a named, directed relationship between two things |
| **actor** | who can do actions: a person in a role, an agent, or a program with an account of its own; an actor is not a kind, has no facts, and has only links |
| **action** | something that an actor can do to a thing of a kind, with the fields and links that it gives; an action only declares, and the tool does not run it |
| **doc** | a Markdown file in `defs/`, whose name ends in `.of.md`, that tells what definitions cannot; a `##` heading in Title Case gives its section a name, and a kind or an action lists the sections that tell more about it |
| **tag** | a label for a purpose that any definition but a doc can carry; the package manifest lists each tag with a name and a description; by default the RDF export includes everything, and an optional list of tags limits it to the items that carry them |
| **rule** | finds things by their links and conditions, and does one thing with the matches; with `type: constraint`, it rejects the matches that break it, and with `type: derivative`, it adds links, kinds or field values for every match; a constraint with no `match` looks at all the facts at once |
| **fact** | a stated thing with its fields and links; a file of facts in `docs/examples/` holds facts, and so does each test, under `facts` |
| **derived fact** | a fact that nobody stated: a derivative adds it, or the `under` or `chains` key of a link implies it; tests can expect one, but no file declares one |
| **test** | its own facts with what they must derive, what they must reject and what a pattern must find in them, or what the definitions must derive about kinds and links |
| **derived term** | what the definitions derive about kinds and links, with no facts: a public service is a service, and a write link implies a use link; tests can expect one |

Fields and links are different: a field is a value of the thing, and a link
points to another thing.

## Reference

Each page describes one part of the language: its purpose, every key that it
takes, and the requirements that the tool checks.

| Page | Covers | Codes |
|---|---|---|
| [Files and statements](reference/files.md) | files, statements, `is:`, names, imports, ids | FL |
| [Packages](reference/package.md) | the manifest, authors, namespaces, the fixed layout, exports, docs | PK, DC |
| [Kinds, fields and value types](reference/kind.md) | kinds, `extends`, the form of ids, unions, fields as a JSON Schema subset, value types | KD, FD, VT |
| [Links](reference/link.md) | links, `under`, `inverse`, `chains` | LK |
| [Actions](reference/action.md) | `is: Action`: what an action works on, what it takes, and which actors can do it | AC |
| [Actors](reference/actor.md) | `is: Actor`: who can do actions, and the links of an actor | AT |
| [Tags](reference/tag.md) | tags, and the export of a subset to RDF | TG |
| [Constraint rules](reference/constraint.md) | `is: Rule` with `type: constraint`: `match`, `filter`, `unless`, messages, constraints with no match, how they run | CN |
| [Derivative rules](reference/derivative.md) | `is: Rule` with `type: derivative`: `match`, `filter`, `derive`, how they run, explanations | DV |
| [Facts](reference/fact.md) | files of facts, facts in tests, derived facts | FC |
| [Tests](reference/test.md) | tests that hold their own facts, derived terms, and `matches`: what a pattern must find in the facts | TS |
| [Future statements](reference/future.md) | `future`: a placeholder, whose problems are warnings | FU |
| [Annotations](reference/annotations.md) | `annotations`: keys and strings for tools, which the language ignores | AN |
| [Views and stylesheets](reference/view.md) | `views/`: views, which present a package and have no authority, and stylesheets, which say how a view looks | VW |

A code that the language no longer uses is not used again. The codes PD1 to
PD4 were the rules of pending changes, which the language no longer has.
