---
title: Create a package — The of-lang tutorial
---

# Create a package

> Step 1 of [the tutorial](README.md).

All entries live in a package. Create one with `of-lang pkg init`:

```bash
mkdir library && cd library
of-lang pkg init
```

It asks a few questions. The default is shown in brackets, and Enter accepts
it:

```text
package name: (@acme/library)
version: (0.1.0)
authors: Ana Lima <ana@acme.example>
rdf namespace: (library)
```

- **package name**: the package's name. The part after `@` is a scope that
  groups related packages.
- **version**: the package's version.
- **authors**: who wrote the package, separated by commas. Each one is a
  name, optionally followed by an email in angle brackets and a web address
  in parentheses.
- **rdf namespace**: a short prefix used when the model is translated into
  RDF (Resource Description Framework, a standard format for describing
  things and their connections).

Your answers go into `package.of.yaml`:

```yaml
# package.of.yaml
package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
```

An author can also be written out in full:

<!-- snippet: skip, the long form of an author, which the package does not use -->
```yaml
# package.of.yaml
authors:
  - name: Ana Lima
    email: ana@acme.example
    url: https://acme.example/ana
```

It also writes `README.md` and creates the folders:

```text
library/
  package.of.yaml  ← your answers
  README.md        ← what the package is for; every package has one
  defs/            ← the model goes here
  examples/        ← facts that describe particular cases go here
  tests/           ← facts that check the model go here
```

To skip the questions and accept every default, run `of-lang pkg init -y`.

Files you add end in `.of.yaml`. Every entry you write from here on has a
name and an `is:` line saying what sort of entry it is.

## What you can ask now

**What is this package?**

```console
$ of-lang pkg info
@acme/library 0.1.0
authors:  Ana Lima <ana@acme.example>
purpose:  knowledge
defines:  nothing yet
exports:  nothing
```

Next: [Define a Kind](02-define-a-kind.md).

More about this: [packages](../../language/reference/package.md) and
[authors](../../language/reference/package.md#authors) in the reference.
