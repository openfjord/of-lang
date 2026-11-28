---
title: Constraints with no match — The OpenFjord modeling language by example
---

# Constraints with no match

> Part of [the language by example](README.md).

A constraint rule can leave out `match`. Then it looks at all the facts at
once. Use it for a fact that must exist.

<table>
<tr>
<td>

A library has a name and a default language. Each field is required, so a
library that gives no default language breaks its kind.

</td>
<td>

```yaml
# defs/library.of.yaml
Library:
  is: Kind
  definition: The library that lends the books. The package describes one library.
  fields:
    name:
      type: string
    defaultLanguage:
      type: string
```

</td>
</tr>
<tr>
<td>

The rule is a constraint, but it has no `match`. Thus it has no variables,
and the tool checks it one time against all the facts.

</td>
<td>

```yaml

oneLibrary:
  is: Rule
  type: constraint
  says: Exactly one library must be defined.
```

</td>
</tr>
<tr>
<td>

The `filter` counts the libraries in the facts. A nested block with only a
kind item counts the things of that kind. The condition holds when the
number is not 1, and then the facts break the rule one time.

</td>
<td>

```yaml
  filter:
    - count:
        match:
          - kind: { name: Library, as: $library }
      does not equal:
        value: 1
```

</td>
</tr>
<tr>
<td>

The message has no placeholders, because the rule has no variables. It
states the rule.

</td>
<td>

```yaml
  message: Exactly one library must be defined.
```

</td>
</tr>
<tr>
<td>

A test holds its own facts, and all the rules run on them. Thus, each test
with facts must define one library. This test defines one, and expects that
nothing is rejected.

</td>
<td>

```yaml
# tests/examples/libraries.of.yaml
import:
  - from: file:../../defs/library.of.yaml
    use: [Library, oneLibrary]

oneLibraryIsDefined:
  is: Test
  says: The facts define one library, with its default language.
  facts:
    - name: library/main
      kind: Library
      fields:
        name: Main library
        defaultLanguage: en
  expect: {}
```

</td>
</tr>
<tr>
<td>

This test defines two libraries, so the facts break the rule.

</td>
<td>

```yaml

twoLibrariesAreDefined:
  is: Test
  says: The facts define two libraries, so they break the rule one time.
  facts:
    - name: library/main
      kind: Library
      fields:
        name: Main library
        defaultLanguage: en
    - name: library/branch
      kind: Library
      fields:
        name: Branch library
        defaultLanguage: fr
  expect:
    rejected: [oneLibrary]
```

</td>
</tr>
</table>

`test` runs the two tests:

```console
$ of-lang test no-match
✓ oneLibraryIsDefined      nothing rejected, as expected
✓ twoLibrariesAreDefined   rejected by oneLibrary, as expected
2 passed, 0 failed
```

More about this: [constraints with no
match](../../language/reference/constraint.md#with-no-match).
