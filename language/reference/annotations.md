---
title: Annotations — The OpenFjord modeling language
---

# Annotations

> Part of [the reference](../README.md#reference).

An annotation is a key and a string value on a statement, for a tool or a
reader that uses the package. The language does not give it a meaning. A
tool that renders docs, tracks owners or links to issues can read it, and
the language itself ignores it.

```yaml
# defs/runbook.of.yaml
Runbook:
  is: Kind
  annotations:
    docs.example.com/owner: platform-team
    docs.example.com/issue: "https://example.com/issues/42"
    reviewed: "2026-12-01"
  definition: The steps that the on-call team follows when a service fails.
```

`annotations` is a key that the language adds to any statement, next to the
keys of the statement itself, in the same way as [`pending`](pending.md) and
[`future`](future.md).

No annotation is well-known: the language reads none of them. Something
that the language must read is a key of the statement. To mark a group of
definitions for an export, use a [tag](tag.md).

## Keys and values

Each value is a string. A tool that needs a list or an object writes it in
the string, for example as JSON. Write a value that YAML would read as a
number, a date or `true` in quotes, such as `"2026-12-01"`.

A key is a name, with an optional prefix and a `/` in front of it:

- The name has 1 to 63 characters: letters, digits, `-`, `_` and `.`. It
  starts and ends with a letter or a digit.
- The prefix is a domain that the tool which reads the annotation owns, such
  as `docs.example.com`. It is lowercase labels, separated by dots, of at
  most 253 characters. Each label has letters, digits and `-`, and starts and
  ends with a letter or a digit.

Thus, two tools with different domains never use the same key. A key with
no prefix, such as `reviewed`, is for the authors of the package.

## What annotations change

Nothing in the language. Checks, rules, tests and exports run as if the
statement had no annotations, and the export to RDF (Resource Description
Framework) leaves them out. A change to an annotation is a patch change
([PK14](package.md#exports)).

## Rules

- **AN1.** Any statement in `defs/`, `examples/` or `tests/` MAY have
  `annotations`. Its value MUST be an object, and each value in it MUST be a
  string. A fact under the `facts` of a test has no `annotations` of its
  own.
- **AN2.** Each key of `annotations` MUST be a name, with an optional prefix
  and `/` in front of it, as [keys and values](#keys-and-values) tells.
- **AN3.** Annotations MUST NOT change what the tool checks, derives,
  rejects or exports. The RDF export MUST leave them out.
