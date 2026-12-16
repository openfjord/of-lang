---
title: Future statements — The OpenFjord modeling language
---

# Future statements

> Part of [the reference](../README.md#reference).

A future statement is a placeholder. It holds the place of something that
the package will describe later, such as a design that is settled but is
not in the first release. Other statements can refer to it already.

```yaml
# defs/service.of.yaml
CostCenter:                  # a placeholder: no definition yet
  is: Kind
  future: true

billedTo:                    # no reads and no definition yet
  is: Link
  from: Service
  to:   CostCenter
  future: true
```

`future` is a key that the language adds to any statement, next to the keys
of the statement itself, in the same way as
[`annotations`](annotations.md). Its only value is `true`.

## Warnings, not errors

The tool reports each problem that involves a future statement as a
warning, not as an error. A warning does not make the tool fail. Thus, a
package can hold a placeholder before the placeholder is complete.

A problem involves a future statement when:

- the problem is in the future statement itself
- the problem names the future statement, such as a reference to it, or a
  fact whose kind or link is the future statement
- a future rule rejects a fact
- a test that fails names the future statement, or fails only because of
  problems that involve future statements, such as a rejection by a future
  rule

A future statement can leave out keys that its page requires, other than
`is`. In the example, `CostCenter` has no `definition`, and `billedTo` has no
`reads` and no `definition`.

All other problems stay errors. A statement that is not future can refer to
a future statement, and a problem in that statement that does not involve
the future statement is an error.

## Rules

- **FU1.** Any statement in `defs/`, `docs/examples/` or `tests/` MAY have
  `future`. Its value MUST be `true`. A fact under the `facts` of a test has
  no `future` of its own: the test is future or not as a whole.
- **FU2.** A future statement MAY leave out keys that its page requires,
  other than `is`.
- **FU3.** The tool MUST report a problem that involves a future statement
  as a warning. A problem involves a future statement when it is in the
  statement, when it names the statement, or when the statement is a rule
  that rejects a fact. A test that fails involves a future statement when it
  names one, or when each of its failures involves one.
- **FU4.** A warning MUST NOT make the tool fail. The tool reports it with
  the errors, marked as a warning.

A problem in `future` itself, such as `future: yes`, breaks FU1 and is an
error.
