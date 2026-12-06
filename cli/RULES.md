# The rules and their tests

<!-- Written by: go test ./test -run TestEveryRuleHasTests -update -->

This page tells, for each numbered rule of the
[reference](../language/README.md#reference), where the tool checks it and
how many cases of `TestRules` break it and keep it. The cases are in
`test/rules/`, one folder for each page. A rule that the tool does not check
has the reason in the last column, and a rule that the tool checks only in
part says what it leaves out; both come from `unenforced` and
`partly` in `test/reference_test.go`.

`TestEveryRuleHasTests` fails when a MUST rule has no case that
breaks it and no case that keeps it, and is not in `unenforced`,
or when this page is not up to date.

| Rule | Page | Level | Checked in | Breaks | Keeps | Note |
|---|---|---|---|---|---|---|
| ID1 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/load/load.go` | 1 | 1 |  |
| ID2 | [action](../language/reference/action.md) | — | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| ID3 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/check/action.go`, `internal/model/internal/shared/check/statement.go`, `internal/model/internal/shared/facts/facts.go` | 2 | 1 |  |
| ID4 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| AC1 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/load/decode.go` | 1 | 1 |  |
| AC2 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/load/decode.go` | 2 | 1 |  |
| AC3 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/check/action.go` | 2 | 1 |  |
| AC4 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/check/action.go` | 2 | 1 |  |
| AC5 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/check/action.go`, `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| AC6 | [action](../language/reference/action.md) | MUST | — | 1 | 1 |  |
| AC7 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/check/action.go` | 1 | 1 |  |
| AC8 | [action](../language/reference/action.md) | — | `internal/model/internal/shared/check/check.go` | 1 | — |  |
| AC9 | [action](../language/reference/action.md) | MUST | `internal/model/internal/shared/load/decode.go` | 1 | 1 |  |
| CN1 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| CN2 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 6 | 2 |  |
| CN3 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| CN4 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 1 | 1 |  |
| CN5 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 4 | 2 |  |
| CN6 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 3 | 2 |  |
| CN7 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 5 | 2 |  |
| CN8 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 4 | 1 |  |
| CN9 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 3 | 1 |  |
| CN10 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 1 | 1 |  |
| CN12 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/load/statement.go` | 1 | 1 |  |
| CN13 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/load/statement.go` | 1 | 1 |  |
| CN15 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| CN16 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| CN20 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/check/statement.go`, `internal/model/internal/shared/load/statement.go` | 2 | 1 |  |
| CN17 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| CN18 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 3 | 1 |  |
| CN19 | [constraint](../language/reference/constraint.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 4 | 1 |  |
| CN14 | [constraint](../language/reference/constraint.md) | — | — | — | — | Not checked: partly unbuilt: the tool reports each violation one time with its message, but shows no explanation: not the facts that the match used, and not the conditions under `unless` that failed |
| DV1 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| DV2 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 6 | 2 |  |
| DV3 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| DV4 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 1 | 1 |  |
| DV5 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/check/statement.go`, `internal/model/internal/shared/lang/rules.go`, `internal/model/internal/shared/load/statement.go` | 4 | 2 |  |
| DV6 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 1 | 1 |  |
| DV7 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 5 | 1 |  |
| DV8 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 4 | 1 |  |
| DV9 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/check/statement.go`, `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| DV10 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 1 | 1 |  |
| DV12 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/load/statement.go` | 3 | 1 |  |
| DV13 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/check/statement.go`, `internal/model/internal/shared/load/statement.go` | 5 | 1 |  |
| DV14 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/check/statement.go` | 1 | 1 |  |
| DV15 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/check/statement.go`, `internal/model/internal/shared/engine/run.go` | 2 | 1 |  |
| DV16 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/load/statement.go` | 2 | 1 |  |
| DV18 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| DV19 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| DV20 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| DV21 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 3 | 1 |  |
| DV22 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 4 | 1 |  |
| DV17 | [derivative](../language/reference/derivative.md) | MUST | `internal/model/internal/shared/engine/stratify.go` | 1 | 1 |  |
| FC1 | [fact](../language/reference/fact.md) | MUST | `internal/model/internal/shared/facts/facts.go` | 3 | 1 |  |
| FC2 | [fact](../language/reference/fact.md) | MUST | `internal/model/internal/shared/facts/facts.go` | 3 | 1 |  |
| FC3 | [fact](../language/reference/fact.md) | MUST | `internal/model/internal/shared/engine/run.go` | 1 | 1 |  |
| FC4 | [fact](../language/reference/fact.md) | MUST | `internal/model/internal/shared/facts/facts.go` | 2 | 1 |  |
| FC5 | [fact](../language/reference/fact.md) | MUST | `internal/model/internal/shared/engine/run.go`, `internal/model/internal/shared/facts/facts.go` | 3 | 1 | Checked in part: `check` of a package checks that each link names a fact of the file; the kind of the fact at each end is checked when the rules run, as in `check <facts.yaml>`, because a derivative can give a thing the kind |
| FC6 | [fact](../language/reference/fact.md) | — | — | 1 | 1 |  |
| FL15 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go` | 2 | 1 |  |
| FL18 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go` | 1 | 1 |  |
| FL1 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go`, `internal/model/internal/shared/source/source.go` | 2 | 1 |  |
| FL21 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/statement.go` | 2 | 1 |  |
| FL2 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/facts/facts.go`, `internal/model/internal/shared/load/decode.go`, `internal/model/internal/shared/load/statement.go`, `internal/model/internal/shared/suite/suite.go` | 2 | 1 |  |
| FL3 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/source/source.go` | 2 | 1 |  |
| FL4 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/facts/facts.go`, `internal/model/internal/shared/load/load.go` | 3 | 1 |  |
| FL5 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go` | 1 | 1 |  |
| FL6 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go` | 3 | 1 |  |
| FL7 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/check/check.go`, `internal/model/internal/shared/check/statement.go`, `internal/model/internal/shared/suite/suite.go` | 4 | 1 |  |
| FL8 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/facts/facts.go` | 3 | 1 |  |
| FL9 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| FL20 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/facts/facts.go`, `internal/model/internal/shared/setup/setup.go`, `internal/model/internal/shared/source/source.go`, `internal/model/internal/shared/source/unused.go` | 2 | 1 |  |
| FL10 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go` | 3 | 1 |  |
| FL11 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go` | 2 | 1 |  |
| FL17 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go` | 1 | 1 |  |
| FL12 | [files](../language/reference/files.md) | MUST | `internal/model/internal/shared/load/load.go` | 2 | 1 |  |
| FL13 | [files](../language/reference/files.md) | MAY | — | — | 1 |  |
| FL14 | [files](../language/reference/files.md) | — | — | 1 | 1 |  |
| FL19 | [files](../language/reference/files.md) | MAY | — | — | 1 |  |
| FL16 | [files](../language/reference/files.md) | SHOULD | — | — | — | Not checked: SHOULD and MAY: the tool does not check free-form text against ASD-STE100 |
| KD1 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 1 | 1 |  |
| KD2 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go`, `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| KD3 | [kind](../language/reference/kind.md) | MAY | — | — | 1 |  |
| KD13 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| KD14 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 2 | 1 |  |
| KD15 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go`, `internal/model/internal/shared/load/decode.go` | 3 | 2 |  |
| KD16 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 2 | 1 |  |
| KD17 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/engine/run.go` | 2 | 1 |  |
| KD18 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 2 | 1 |  |
| KD19 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| KD20 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/action.go`, `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| KD21 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/action.go` | 3 | 1 |  |
| KD22 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go`, `internal/model/internal/shared/world/world.go` | 1 | 1 |  |
| KD23 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/engine/ids.go` | 1 | 1 |  |
| KD7 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go`, `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| KD8 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| KD9 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| KD10 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/statement.go`, `internal/model/internal/shared/facts/facts.go` | 2 | 1 |  |
| KD11 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/engine/run.go` | 1 | 1 |  |
| KD12 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| FD1 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| FD2 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| FD3 | [kind](../language/reference/kind.md) | SHOULD | — | — | — | Not checked: SHOULD: the tool accepts a field with both `optional: true` and a `default` |
| FD4 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 2 | 1 |  |
| FD5 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 3 | 1 |  |
| FD6 | [kind](../language/reference/kind.md) | — | `internal/model/internal/shared/load/decode.go` | 2 | 1 |  |
| FD7 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| FD8 | [kind](../language/reference/kind.md) | SHOULD | — | — | — | Not checked: SHOULD: the tool does not ask for a part with a `const` in each choice of a `oneOf` of objects |
| FD9 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 7 | 2 |  |
| VT1 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 1 | 1 |  |
| VT2 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/load/decode.go` | 1 | 1 |  |
| VT3 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 5 | 1 |  |
| VT4 | [kind](../language/reference/kind.md) | — | — | 2 | 1 |  |
| VT5 | [kind](../language/reference/kind.md) | — | — | 1 | 1 |  |
| VT6 | [kind](../language/reference/kind.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| LK1 | [link](../language/reference/link.md) | MUST | `internal/model/internal/shared/check/check.go` | 3 | 1 |  |
| LK2 | [link](../language/reference/link.md) | MUST | `internal/model/internal/shared/load/decode.go` | 3 | 1 |  |
| LK3 | [link](../language/reference/link.md) | MUST | `internal/model/internal/shared/load/decode.go` | 4 | 1 |  |
| LK4 | [link](../language/reference/link.md) | MUST | `internal/model/internal/shared/check/check.go`, `internal/model/internal/shared/load/decode.go` | 4 | 1 |  |
| LK5 | [link](../language/reference/link.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| PK1 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/load.go` | 2 | 3 |  |
| PK2 | [package](../language/reference/package.md) | MAY | — | — | — | Not checked: permission only: the author chooses the layout of the folders |
| PK3 | [package](../language/reference/package.md) | SHOULD | — | — | — | Not checked: SHOULD: the tool does not check that a definition is in the file of its topic |
| PK4 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/manifest.go` | 3 | 1 |  |
| PK5 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/manifest.go` | 2 | 1 |  |
| PK15 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/manifest.go` | 3 | 1 |  |
| PK16 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/load.go` | 1 | 1 | Checked in part: the tool checks the name of the lock file; it does not write the lock file or read the versions in it |
| PK6 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/manifest.go` | 2 | 1 |  |
| PK7 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/load.go`, `internal/model/internal/shared/load/manifest.go` | 1 | 1 |  |
| PK17 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/manifest.go` | 5 | 1 |  |
| PK8 | [package](../language/reference/package.md) | MUST | — | 1 | 1 |  |
| PK9 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/load.go`, `internal/model/internal/shared/load/manifest.go` | 3 | 1 |  |
| PK10 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/load.go` | 1 | 1 |  |
| PK11 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/check/check.go` | 3 | 1 |  |
| PK12 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/check/check.go`, `internal/model/internal/shared/check/statement.go` | 3 | 1 |  |
| PK13 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/check/check.go`, `internal/model/internal/shared/load/manifest.go` | 4 | 1 |  |
| PK14 | [package](../language/reference/package.md) | MUST | — | — | — | Not checked: unbuilt: the change report, which tells the smallest version step for a pending change |
| DC1 | [package](../language/reference/package.md) | MUST | — | 1 | 1 |  |
| DC2 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/check/check.go` | 2 | 1 |  |
| DC3 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/load/decode.go` | 5 | 1 |  |
| DC4 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| DC5 | [package](../language/reference/package.md) | MUST | `internal/model/internal/shared/check/check.go` | 1 | 1 |  |
| DC6 | [package](../language/reference/package.md) | — | — | 1 | 1 |  |
| PD1 | [pending](../language/reference/pending.md) | MUST | `internal/model/internal/shared/source/pending.go` | 5 | 1 |  |
| PD2 | [pending](../language/reference/pending.md) | MUST | `internal/model/internal/shared/source/pending.go` | 2 | 1 |  |
| PD3 | [pending](../language/reference/pending.md) | MUST | `internal/model/internal/shared/source/pending.go` | 1 | 1 |  |
| PD4 | [pending](../language/reference/pending.md) | MUST | — | 2 | 1 | Checked in part: `check` checks the version with the change and the version without it; `test` runs the tests of the version with the change only |
| TG2 | [tag](../language/reference/tag.md) | MUST | `internal/model/internal/shared/load/manifest.go` | 1 | 1 |  |
| TG3 | [tag](../language/reference/tag.md) | MUST | `internal/model/internal/shared/check/tags.go`, `internal/model/internal/shared/load/decode.go` | 4 | 1 |  |
| TG4 | [tag](../language/reference/tag.md) | MUST | `internal/model/internal/shared/load/decode.go` | 1 | 1 |  |
| TG5 | [tag](../language/reference/tag.md) | MUST | `internal/model/internal/shared/check/tags.go` | 7 | 2 |  |
| TS1 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/suite/suite.go` | 3 | 1 |  |
| TS19 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/facts/facts.go` | 5 | 1 |  |
| TS2 | [test](../language/reference/test.md) | — | — | 4 | 1 |  |
| TS3 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/suite/suite.go` | 3 | 1 |  |
| TS18 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/suite/suite.go` | 4 | 1 |  |
| TS22 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/suite/suite.go` | 2 | 1 |  |
| TS15 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/suite/suite.go` | 3 | 1 |  |
| TS21 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/load/statement.go`, `internal/model/internal/shared/suite/suite.go` | 3 | 1 |  |
| TS5 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 6 | 1 |  |
| TS6 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go`, `internal/model/internal/shared/suite/suite.go` | 4 | 3 |  |
| TS7 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 4 | 2 |  |
| TS8 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 7 | 3 |  |
| TS9 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/suite/suite.go` | 3 | 1 |  |
| TS10 | [test](../language/reference/test.md) | — | — | 2 | 1 |  |
| TS11 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| TS12 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| TS13 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 2 | 1 |  |
| TS14 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 1 | 1 |  |
| TS16 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 5 | 1 |  |
| TS17 | [test](../language/reference/test.md) | MUST | `internal/model/internal/shared/lang/rules.go` | 4 | 1 |  |
