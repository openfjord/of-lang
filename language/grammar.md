---
title: Grammar — The OpenFjord modeling language
---

# Grammar

> Part of [the OpenFjord modeling language](README.md). This page gives the
> syntax of the language as a formal grammar. [The reference](README.md#reference)
> gives the meaning and every rule.

The grammar describes the tree of data in a file: mappings, lists and
scalars. It does not describe YAML or JSON text. Thus, the same grammar
applies to every form of the language ([principle 7](README.md#principles)).

The grammar tells which keys a statement can have, which keys it must have,
and what sort of value each key takes. Rules that need more than one
statement, such as imports, kinds that extend kinds, and types, are not in
the grammar. [What the grammar does not cover](#what-the-grammar-does-not-cover)
lists them.

## Notation

The notation is EBNF (Extended Backus–Naur Form), with three additions for
mappings and lists.

| Written | Means |
|---|---|
| `A ::= …` | the production of `A` |
| `A \| B` | `A` or `B` |
| `( … )` | a group |
| `A?`, `A*`, `A+` | `A` zero or one time, zero or more times, one or more times |
| `"text"` | this exact text: a key, or a scalar value |
| `[a-z]` | one character from the set |
| `{ k: A, j?: B }` | a mapping with exactly these keys, in any order; `?` after a key makes the key optional |
| `M & N` | one mapping that has the keys of `M` and the keys of `N` |
| `map(K, V)` | a mapping where each key matches `K` and each value matches `V` |
| `list(A)`, `list1(A)`, `list2(A)` | a list of zero or more, one or more, two or more `A` |

A mapping has no keys other than the keys that its production gives
([FL2](reference/files.md#statements)).

## Names and scalars

```ebnf
UpperName    ::= [A-Z] [A-Za-z0-9]*                      (* UpperCamelCase *)
LowerName    ::= [a-z] [A-Za-z0-9]*                      (* lowerCamelCase *)
LinkName     ::= [a-z] [a-z0-9]* ( [A-Z] [a-z0-9]* )+    (* lowerCamelCase, two words or more *)
TagName      ::= LowerName
Var          ::= "$" [a-z] [A-Za-z0-9]*
FactId       ::= Text                                    (* any text, usually a path *)
FieldName    ::= Text
PartName     ::= Text
Name         ::= UpperName | LowerName

KindRef      ::= UpperName                                (* also "Identity", the built-in kind; not built yet *)
ValueTypeRef ::= UpperName
DocRef       ::= UpperName
LinkRef      ::= LinkName                                (* a link, or an inverse name *)
ConstraintRef ::= LowerName                              (* a rule of type constraint *)
ActionName   ::= LinkName                                (* lowerCamelCase, two words or more *)

Text         ::= (* a string *)
Bool         ::= "true" | "false"
Number       ::= (* an exact decimal number *)
Nat          ::= "0" | [1-9] [0-9]*                      (* a whole number, 0 or more *)
Positive     ::= [1-9] [0-9]*                            (* a whole number, 1 or more *)
Value        ::= Text | Number | Bool | list(Value) | map(Text, Value)   (* never null *)

FileSource   ::= "file:" Path
Path         ::= Text                                    (* relative to the file; "../" goes up *)
```

No statement is named `import` ([FL5](reference/files.md#statements)).

## Packages

```ebnf
Package      ::= Manifest LockFile? ( "defs/" DefsFile* )? ( "docs/" Markdown* )?
                 ( "examples/" ExamplesFile* )? ( "tests/" TestsFile* )?

FileName     ::= Text ".of." Form
Form         ::= "yaml" | "yml" | "json"                 (* one form in each package *)
```

The manifest is `package.yaml` or `package.yml`. The lock file is
`package.lock.yaml` or `package.lock.yml`. The tool writes the lock file,
so this page does not give its grammar. In `defs/`, `docs/`, `examples/`
and `tests/`, the author chooses the folders. A folder that has no files can
be absent.

### The manifest

```ebnf
Manifest     ::= { package: PackageName,
                   version: Version,
                   authors: list1(Author),
                   rdfNamespace: Text,
                   dependsOn?: map(PackageName, Range),
                   exports?: Exports,
                   openFor?: list(OpenPoint),
                   tags?: list(TagItem) }

PackageName  ::= ( "@" Segment "/" )? Segment
Segment      ::= [a-z] [a-z0-9-]*
Version      ::= Nat "." Nat "." Nat
Range        ::= Version | ( "^" | "~" ) Nat "." Nat ( "." Nat )?

Exports      ::= { kinds?: list(KindRef), links?: list(LinkName), valueTypes?: list(ValueTypeRef) }
OpenPoint    ::= { extend: KindRef } | { under: LinkName }
TagItem      ::= { name: TagName, description: Text }

Author       ::= AuthorText
               | { name: Text, email?: Email, url?: Url }
AuthorText   ::= Text ( " "* "<" Email ">" )? ( " "* "(" Url ")" )?   (* "Name <email> (url)" *)
Email        ::= Text "@" Text
Url          ::= (* an absolute URI, such as https://acme.example/ana *)
```

## Files

```ebnf
DefsFile     ::= Imports
               & map(UpperName, Kind | ValueType | Doc)
               & map(LinkName, Link)
               & map(LowerName, Rule)
               & map(ActionName, Action)                 (* not built yet *)

ExamplesFile ::= Imports
               & map(FactId, Fact)

TestsFile    ::= Imports
               & map(LowerName, Test)

Imports      ::= { import?: list(Import) }
Import       ::= { from: Source, use: list1(Use) }
Source       ::= "file:" Path | "pkg:" PackageName
Use          ::= Name | { name: Name, as: Name }
```

The `is:` key of a statement tells which production it matches.

## Pending changes

Each statement in `defs/`, `examples/` and `tests/` can carry the marks of a
[pending change](reference/pending.md). In the productions below, a
statement is its `is:` key, its body, and the marks:

```ebnf
Pending(Body) ::= { pending?: "added" | "removed" }
                | { pending: "updated", was: Body }
```

`was` holds the body only: the statement without `is`, `pending` and `was`.

## Definitions

### Kinds

```ebnf
Kind         ::= { is: "Kind" } & ( KindBody & Pending(KindBody)
                                  | UnionBody & Pending(UnionBody) )

KindBody     ::= { definition: Text,
                   extends?: KindRef,
                   id?: IdForm,                          (* not built yet *)
                   examples?: list(Text),
                   notExamples?: list(Text),
                   fields?: map(FieldName, Field),
                   links?: map(LinkRef, Count),
                   tags?: list(TagName),
                   docs?: list(DocRef) }

UnionBody    ::= { definition: Text,
                   oneOf: list2(KindRef),
                   examples?: list(Text),
                   notExamples?: list(Text),
                   links?: map(LinkRef, Count),
                   tags?: list(TagName),
                   docs?: list(DocRef) }

Count        ::= ( "exactly" | "at least" | "at most" ) " " Positive
               | "none"

IdForm       ::= ( IdText | "{" IdPart "}" )+           (* one part or more *)
IdText       ::= (* text with no "{" and no "}" *)
IdPart       ::= FieldName | LinkName                    (* a field, or a link counted exactly 1 *)
```

A union has no `extends` and no `fields` ([KD8](reference/kind.md#unions),
[KD12](reference/kind.md#unions)).

### Fields and value types

```ebnf
Field        ::= Schema & { optional?: "true", default?: Value }

Schema       ::= { type?: TypeName,
                   enum?: list1(Value),
                   const?: Value,
                   pattern?: Text,                       (* a regular expression *)
                   minLength?: Nat,
                   maxLength?: Nat,
                   format?: Format,
                   minimum?: Number,
                   maximum?: Number,
                   items?: Schema,
                   properties?: map(PartName, Field),
                   oneOf?: list1(Schema) }               (* a choice takes no optional and no default *)

TypeName     ::= "string" | "integer" | "number" | "boolean" | "array" | "object"
               | ValueTypeRef
Format       ::= "date" | "date-time" | "duration" | "uri"

ValueType    ::= { is: "ValueType" } & ValueTypeBody & Pending(ValueTypeBody)
ValueTypeBody ::= { definition: Text, tags?: list(TagName), default?: Value } & Schema
```

### Links

```ebnf
Link         ::= { is: "Link" } & LinkBody & Pending(LinkBody)

LinkBody     ::= { from: KindRef,
                   to: KindRef,
                   reads: Text,                          (* holds "{from}" and "{to}" *)
                   definition: Text,
                   under?: LinkName,
                   inverse?: LinkName,
                   chains?: Bool,
                   tags?: list(TagName) }
```

### Docs

```ebnf
Doc          ::= { is: "Doc" } & DocBody & Pending(DocBody)
DocBody      ::= { path: FileSource }                    (* a .md file in docs/ *)
```

In a Markdown file in `docs/`, a link or an embed points to a file of
definitions, and can name one statement:

```ebnf
DocLink      ::= "[" Text "](" Path "#" Name ")"         (* a link to a statement *)
Embed        ::= "![](" Path ( "#" Name )? ")"           (* a statement, or a full file, embedded *)
```

### Actions

Not built yet.

```ebnf
Action       ::= { is: "Action" } & ActionBody & Pending(ActionBody)
ActionBody   ::= { definition: Text,
                   actsOn: KindRef,
                   takes?: list(FieldName | LinkRef),
                   by: list1(KindRef),                   (* identity kinds, or unions of them *)
                   examples?: list(Text),
                   notExamples?: list(Text),
                   tags?: list(TagName),
                   docs?: list(DocRef) }
```

### Rules

```ebnf
Rule         ::= Constraint | Derivative

Constraint   ::= { is: "Rule", type: "constraint" } & ConstraintBody & Pending(ConstraintBody)
ConstraintBody ::= { says: Text,                         (* no "$" word *)
                     match: Match,
                     filter?: Conditions,
                     unless?: Conditions,
                     message: Message,
                     tags?: list(TagName) }
                 | { says: Text,                         (* no match: all the facts at once *)
                     filter: Conditions,
                     unless?: Conditions,
                     message: MessageText,               (* no slots *)
                     tags?: list(TagName) }

Derivative   ::= { is: "Rule", type: "derivative" } & DerivativeBody & Pending(DerivativeBody)
DerivativeBody ::= { says: Text,                         (* no "$" word *)
                     match: Match,
                     filter?: Conditions,
                     derive: list1(DeriveItem),
                     tags?: list(TagName) }

DeriveItem   ::= { link: LinkRef, from: Var, to: Var }
               | { node: Var, becomes: KindRef }
               | { node: Var, field: FieldName, "set to": Operand }
```

### Match and conditions

Rules and the patterns of tests use the same `match` and conditions.

```ebnf
Match        ::= list1(MatchItem)
MatchItem    ::= KindItem | LinkItem
KindItem     ::= { kind: { name: KindRef, as?: Var } }   # as only in a nested block with no link items
LinkItem     ::= { link: LinkRef, from: End, to: End, repeated?: Bool }
End          ::= Var | KindRef

Conditions   ::= list1(Condition)
Condition    ::= Subject & Check
               | { "at least one": Block }
               | { none: Block }
               | { count: Block } & CountCheck
               | { "any of": Conditions }

Block        ::= { match: Match, filter?: Conditions }

Subject      ::= { node: Var }
               | { node: Var, field: FieldName, part?: Part }
Part         ::= PartName | list1(PartName)              (* from the outer part to the inner part *)

Check        ::= { CompareWord: Operand }
               | { "is one of": { values: list1(Value) } }
               | { "is a": KindRef }
               | { "is set": "true" }                    (* only with a field *)
               | { "is not set": "true" }                (* only with a field *)

CompareWord  ::= "equals" | "does not equal"
               | "is above" | "is below"
               | "is at least" | "is at most"
CountCheck   ::= { CompareWord: { value: Nat } }

Operand      ::= { value: Value }
               | { "same as": SameAs }
SameAs       ::= Var
               | { node: Var, field?: FieldName }
```

### Messages

```ebnf
Message      ::= ( MessageText | Slot )*
Slot         ::= "{" Var ( ":" " "* FieldName )? "}"     (* an id, or the value of a field *)
MessageText  ::= (* any text with no "{" *)
```

## Facts and tests

```ebnf
Fact         ::= { is: "Fact" } & FactBody & Pending(FactBody)
FactBody     ::= { kind: KindRef,
                   fields?: map(FieldName, Value),
                   links?: map(LinkRef, FactId | list1(FactId)) }

Test         ::= { is: "Test" } & TestBody & Pending(TestBody)
TestBody     ::= { says: Text, facts?: list(TestFact), expect: Expect }
TestFact     ::= { name: FactId } & FactBody                (* no is: everything under facts is a fact *)
Expect       ::= { derived?: list(Expected),
                   notDerived?: list(Expected),
                   rejected?: list(Rejected),
                   matches?: list(Pattern) }

Expected     ::= ExpectedFact | Term
ExpectedFact ::= { link: LinkRef, from: FactId, to: FactId }
               | { node: FactId, becomes: KindRef }
               | { node: FactId, field: FieldName, "set to": { value: Value } }
Term         ::= { kind: KindRef, "is a": KindRef }
               | { kind: KindRef, "never is": KindRef }
               | { kind: KindRef, "can have": LinkRef }
               | { link: LinkRef, implies: LinkRef }
               | { link: LinkRef, chains: "true" }
               | { link: LinkRef, "inverse of": LinkRef }

Rejected     ::= ConstraintRef
               | { kind: KindRef, link: LinkRef }        (* a broken link count *)
               | { kind: KindRef, id: "true" }           (* a wrong id; not built yet *)

Pattern      ::= { match: PatternMatch,
                   filter?: Conditions,
                   unless?: Conditions,
                   are: list(Row) }
Row          ::= map(Var, FactId)                        (* each variable of the pattern's match *)
```

`PatternMatch` is `Match`, but an `End` can also be the id of one of the
facts of the test, as in `to: book/dune`:

```ebnf
PatternMatch ::= (* Match, with End ::= Var | KindRef | FactId *)
```

A name that the file defines or imports is a kind. Any other end that is
not a variable is the id of a fact.

## What the grammar does not cover

A file that matches the grammar can still break a rule. These rules need
more than the tree of one statement:

| Rules | What they need |
|---|---|
| [FL6–FL20](reference/files.md) | the names of a package, its imports and its files |
| [PK](reference/package.md), [DC](reference/package.md#docs) | the dependencies, the exports and the files in `docs/` |
| [KD](reference/kind.md), [FD](reference/kind.md#field-rules), [VT](reference/kind.md#value-types) | the kinds that a kind extends, link counts, and the types of fields |
| [LK](reference/link.md#rules) | the `from` and `to` of a link, and the links that it is `under` |
| [TG](reference/tag.md#rules) | the tags of the manifest, and the definitions that a tagged definition refers to |
| [CN](reference/constraint.md#rules), [DV](reference/derivative.md#rules), [TS](reference/test.md) | where each variable is declared and used, the kinds at the ends of links, and the types of comparisons |
| [FC](reference/fact.md#rules) | the kind of each fact, and the facts in the same file or the same test |
| [PD](reference/pending.md#rules) | the two versions of a package |
