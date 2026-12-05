---
title: Pending changes — The OpenFjord modeling language
---

# Pending changes

> Part of [the reference](../README.md#reference).

A pending change is a change to a package that nobody has accepted yet. The
change is in the files of the package, as a `pending` object on each
statement that it adds, removes or updates. Thus, the tool and a user interface can show what the
change does without git.

```yaml
# defs/service.of.yaml
Engineer:                    # the change adds this statement
  is: Kind
  definition: A person who builds and runs services in one or more teams.
  pending: { added: true }

serviceHasOneOwner:          # the change removes this statement
  is: Rule
  type: constraint
  says: Exactly one team owns each service.
  match:
    - kind: { name: Service, as: $service }
  filter:
    - count:
        match:
          - link: ownedBy
            from: $service
            to:   Team
      does not equal:
        value: 1
  message: "{$service} must have exactly one team that owns it."
  pending: { removed: true }

SharedService:               # the change updates this statement
  is: Kind
  extends: Service
  definition: A service that three or more other services depend on, so a change to it needs extra care.
  pending:
    updated:
      extends: Service
      definition: A service that many other services depend on, so a change to it needs extra care.
```

`pending` is an annotation: a key that the language adds to any statement,
next to the keys of the statement itself. Everything about the change to the
statement is in it. It never clashes with the names of fields or links,
because those names are always one level lower
([statements](files.md#statements)).

`pending` has exactly one key, which tells what the change does to the
statement:

| Key | Value | The change |
|---|---|---|
| `added` | `true` | adds the statement |
| `removed` | `true` | removes the statement |
| `updated` | the whole statement as it was before the change, without `is` and `pending` | updates the statement |

An updated statement shows its new version. `updated` keeps the old version,
so that the tool can show the difference and can reject the change. In this
example, the update changes the definition of `SharedService`.

## One change at a time

All the `pending` objects in a package together are its pending change. A package has
one pending change or none. The change has no name.

The package has two versions:

| Version | Added statements | Removed statements | Updated statements |
|---|---|---|---|
| without the change | not included | included, as written | the version under `updated` |
| with the change | included | not included | the new version |

The tool checks the two versions. The [change report](../../cli/README.md#the-change-report)
compares them: what the change states, what newly follows, what no longer
follows, and what is rejected.

Other packages see only the version without the change. A pending change has
no effect outside its package until somebody accepts it.

## Accepting and rejecting

To accept the change, the tool does these steps as one operation:

1. It deletes each removed statement.
2. It deletes `pending` from each added and updated statement.

To reject the change, the tool does these steps as one operation:

1. It deletes each added statement.
2. It replaces each updated statement with the version under `updated`.
3. It deletes `pending` from each removed statement.

## Rules

- **PD1.** Any statement in `defs/`, `examples/` or `tests/` MAY have `pending`.
  `pending` MUST have exactly one key: `added` or `removed`, with the value
  `true`, or `updated`. A fact under the `facts` of a test
  has no `pending` of its own: the change marks the whole test.
- **PD2.** `updated` MUST hold the whole statement as it was before the
  change, without `is` and `pending`.
- **PD3.** An update MUST NOT change `is`. To change what a statement is,
  the change removes the statement and adds a different one.
- **PD4.** The version without the change and the version with the change
  MUST each pass every rule in this specification.

The manifest and the Markdown files in `docs/` have no
`pending` objects. A pending change to them is deferred.
