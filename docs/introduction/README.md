---
title: Tutorial — The OpenFjord modeling language
---

# The of-lang tutorial

> Part of [the OpenFjord modeling language](../../language/README.md).

Modelling a lending library, one building block at a time.

of-lang is a language for describing a domain precisely: which things exist
in it, how they connect, and which rules they must follow. You write it in
YAML, a plain-text format of indented `key: value` lines. A program called a
checker compares a description against its rules and reports every break.

Everything belongs to one of two layers:

- **The model** says what *can* exist and what's allowed.
- **Facts** say what *does* exist in a particular case.

In this tutorial you'll build a small model of a library. Each step adds one
idea.

1. [Create a package](01-create-a-package.md)
2. [Define a Kind](02-define-a-kind.md)
3. [Shape values with a ValueType](03-shape-values-with-a-value-type.md)
4. [Connect Kinds with Links](04-connect-kinds-with-links.md)
5. [Special cases and alternatives](05-special-cases-and-alternatives.md)
6. [Write Facts](06-write-facts.md)
7. [Write a Constraint](07-write-a-constraint.md)
8. [Infer with a Derivative](08-infer-with-a-derivative.md)
9. [Prove the rules with Tests](09-prove-the-rules-with-tests.md)
10. [Share the package](10-share-the-package.md)

Each step ends with what you can ask the tool about the package at that
point: the commands, and what they print. [The tool's
page](../../cli/README.md#commands) tells more about each command.

## The package after each step

The folder [`steps/`](steps/) holds the package as it is after each step:
`steps/step-01` after step 1, `steps/step-02` after step 2, and so on. Each
one is a full package that the tool accepts. `steps/step-10` holds the same
files as [the example package](../../examples/library/).

## Other ways to learn

- [The language by example](../by-example/README.md) has one short page for
  each thing in the language.
- [The cheat sheet](../../language/cheatsheet.md) shows all of the syntax on
  one page.
- [The reference](../../language/README.md#reference) gives each rule.
- `of-lang docs` shows the cheat sheet, the reference and the language by
  example, as the version of the tool that you have knows them.
