# Contributing

## Changelog

Every change that a user of the language or the tool would notice gets an
entry in the changelog for its major version, `changelog/vN.md`, under the
next version's heading:

```markdown
## [0.2.0] - 2026-12-01

### Added
- **of-lang**: ...

### Changed
- **language**: ...
```

Group entries under `Added`, `Changed`, `Fixed` and `Removed`, and start each
with the part it touches in bold: `language`, `of-lang`, `examples` or
`docs`. The
entry becomes the release notes, so links in it must be full URLs. A new major
version starts a new file, and gets a line in
[`changelog/README.md`](changelog/README.md).

## Tests of the rules

Each numbered rule of the [reference](language/README.md#reference), such
as **CN1.**, has cases in `cli/test/rules/`, one folder for each page and
one file for each case: a case that breaks the rule and expects its
problems, and a case that keeps the rule and expects the package to pass.
A case is a small package in one file. It starts with a header, and each
file of the package follows a line `-- path --`:

```text
# FD9 (language/reference/kind.md):
# `enum` MUST be a list of one or more values that are all text or all
# numbers.

rule: FD9
case: enum of text and numbers
command: check
fails with:
  FD9: the values of enum are all of one type; fiction is text, and 2 is a number

-- defs/library.of.yaml --
Book:
  is: Kind
  definition: A title the library holds.
  fields:
    title: { type: string }
    genre:
      enum: [fiction, 2]  # breaks FD9
```

- The lines that start with `#` are the text of the rule, as the
  reference words it. `TestCasesQuoteTheirRule` fails when they differ;
  write them again with
  `cd cli && go test ./test -run TestCasesQuoteTheirRule -update`.
- `case` says what the case does, in a few words.
- `command` runs on the package, with `--format json`. A path in it, such
  as `run examples/week.of.yaml`, is a file of the package.
- `fails with` lists, one on each line under it, every problem that the
  command reports, in the order that it reports them; nothing more and
  nothing less. A problem is `RULE: message` for a problem with a rule,
  `rejected by CONSTRAINT: message` for facts that a constraint rejects,
  and `test NAME: message` for a test that fails. A message names a file
  of the package by its path in the package.
- `passes`, in place of `fails with`, means that the command must pass and
  report no problem.
- Each line that a problem points at carries the mark `breaks RULE`, with
  the rule of the case, and each line with that mark has a problem. In YAML
  the mark is a comment at the end of the line: `# breaks FD9`. A problem
  about a whole file, such as a file with the wrong name, needs no mark.

A case with no manifest gets one for `@acme/library`.

### How to write a case

A reader opens one file and understands it without any other file, and
without knowing how the case was made:

1. **`case` tells the whole story** in one or two full sentences: what the
   package does that matters to the rule, naming the statement and the
   key, and why that breaks or keeps the rule. For example: "The field
   genre of Book lists `fiction` and `2`, text and a number in one enum, so
   `check` fails." When the problems name a different rule, `case` says
   why that rule reports it.
2. **The line that matters is marked**: `# breaks FD9`, which the runner
   checks, or `# keeps FD9` in a case that passes. A case about a file or
   a folder, not a line, has no mark.
3. **The package holds only what the case needs.** Each statement, field,
   condition and fact is there for a reason that the case gives or that
   the marked line needs. Nothing is left over from another case.
4. **The words are true.** Names, `definition`, `says`, `reads` and
   `message` describe what the statement does in this package.
5. **A failing case breaks only its rule.** With the marked lines put right,
   the package passes. The runner checks that the problems all name one
   rule, or none.
6. **A passing case shows the rule kept**, the way `case` says: a field that
   facts leave out has a fact that leaves it out.


[`cli/RULES.md`](cli/RULES.md) tells, for each rule, where the tool checks
it and how many cases break it and keep it. `TestEveryRuleHasTests` fails
when a MUST rule has no case of each sort and is not in `unenforced`, with
the reason, or when the page is not up to date. After a change to a rule or
to its cases, write the page again:

```bash
cd cli && go test ./test -run TestEveryRuleHasTests -update
```

## Snippets in the reference

Every YAML snippet in `language/reference/` is a file of the platform
example, `examples/platform`, or a part of one. A snippet that is not, such
as the forms of a key, carries the mark `<!-- snippet: skip, why -->` on the
line before it. It starts with a comment that
names the file, such as `# defs/service.of.yaml`. A statement that the
platform example has must be the same in the snippet, and a new statement must keep the package valid. Check
them with:

```bash
uv run scripts/check_snippets.py
```

The snippets workflow (`.github/workflows/snippets.yml`) runs this check on
each push to `main` and on each pull request.

## By-example pages

Each page in `docs/by-example/` shows one thing in the language. The folder
with the name of the page is a package: `defaults.md` shows the package in
`defaults/`. The page is a table with one row for each step, with the text
in the left cell and the code in the right cell:

````markdown
<table>
<tr>
<td>

`tier` has a default. A service that gives no tier is `standard`.

</td>
<td>

```yaml
    tier:
      enum: [critical, standard]
      default: standard
```

</td>
</tr>
</table>
````

The code cells of a page, joined in order, must be exactly the files of the
package. The first block of each file starts with a comment that names the
file, such as `# defs/service.of.yaml`, and the blocks after it continue that
file. A page can leave out the manifest. The snippets check also runs
`of-lang check` and `of-lang test` on each package.

The top `README.md` and the home page of the site, `docs/home.md`, show the
package in `examples/quickstart`. Each of their YAML blocks starts with a comment that names a package and a file,
such as `# depends-on/defs/services.of.yaml`, and must be exactly that file. Each
console block holds one `of-lang` command and its output. The snippets check
runs each command in `examples/quickstart` and compares the output.

Add each new page to the list in `docs/by-example/README.md`, under the
heading of its group. The list also sets the place of the page in the
navigation of the site, and each heading is a group there.

## The tutorial

The ten steps in `docs/introduction/` grow the library package one idea at
a time. Each step is one page, and ends with a "What you can ask now"
section: the questions that the package can answer at that point, with the
command and its output.

`steps/step-NN` holds the package as it is after step `NN`, and the last one
has exactly the files of `examples/library`. An earlier package is that
package with less in it: a step adds files, statements, and keys to
statements.

Each YAML snippet starts with a comment that names its file, such as
`# defs/library.of.yaml`, and shows whole statements. Each statement, import
block and manifest key that a snippet shows must be the same as in the
package of its step. A statement with a pending change follows the rule for
the reference: the version without the change must be the same. Tool output
goes in a `console` block, with one `of-lang` command and what it prints, and
the command must print that output when it runs in the package of the step.

A snippet that the check cannot compare carries a mark on the line before
it:

- `<!-- snippet: skip, why -->`: the check skips the block. Use it for an
  earlier version of a statement that a later snippet replaces, for a file
  of a different package, and for the output of a command that runs on a
  changed copy of a file or in a different package. Every other console
  block runs, so the tool must have its command.
- `<!-- snippet: part, why -->`: the block shows some lines of one file,
  after the comment that names it. The lines must be in the file in the same
  order, with no line between them.

The snippets check compares each step with its package, compares the last
package with `examples/library`, and runs `of-lang check` and `of-lang test`
on each package.

Add each new step to the list in `docs/introduction/README.md`, which also
sets its place in the navigation of the site.

## The site

The documentation site holds each Markdown file that starts with a block
that gives its `title`. Build it into `_site/` with:

```bash
uv run scripts/build_site.py
```

The build fails when a link points at a file or a heading that does not
exist, or when a page is missing from the navigation. The template, the
stylesheet and the theme script are in `scripts/site/`. The groups of the
navigation are at the top of the script.

The home page of the site is `docs/home.md`. The top `README.md` is for
readers on GitHub: it is shorter, and it is not a page of the site.

Text that makes sense on GitHub but not on the site, such as the link to
the site, goes between a line `<!-- not on the site -->` and a line
`<!-- end -->`. GitHub shows it, and the site leaves it out.

Each page carries the tags that a link preview reads: its title, its first
paragraph as the description, its address, and the picture
`docs/images/share.png`, which is 1200 by 630 pixels.

A diagram is an SVG file whose top element has the class `d-root`, such as
`docs/images/of-lang-flow.svg`. Its colors are variables, and one block
gives the light colors for a reader whose system is set to light. GitHub
shows the file as an image. The site draws it into the page, where the same
block follows the light and dark switch of the site.

The site workflow (`.github/workflows/site.yml`) builds the site on each
pull request, and publishes it to GitHub Pages on each push to `main`.

## Icons of the vocabulary

On the site, each word of the [vocabulary](language/README.md#vocabulary)
has an icon of its own. The icon is in the vocabulary table, and next to the
title and the navigation entry of each page of the reference that is about
that one word. The
icons come from [Tabler Icons](https://tabler.io/icons), under the MIT
license (`scripts/site/tabler-icons.LICENSE`).

`ICONS` in `scripts/build_site.py` gives each word the name of its icon and
its code point in the font, and `PAGE_WORDS` gives each such page its word.
The build fails when a word of the vocabulary has no icon, or when two words
have the same icon.

`scripts/site/tabler-icons.woff2` holds only the icons in use. To add or
change an icon, make the file again from the full font of Tabler Icons, with
the code points in `ICONS`:

```bash
uvx --from fonttools --with brotli pyftsubset tabler-icons.woff2 \
  --unicodes=U+eaff,U+ebcc --flavor=woff2 \
  --output-file=scripts/site/tabler-icons.woff2
```

## Releasing

One version covers the whole repository. To release version `X.Y.Z`:

1. Make sure `changelog/vN.md` has a `## [X.Y.Z] - <date>` entry, with the
   release date, on `main`.
2. Tag that commit and push the tag:

   ```bash
   git tag vX.Y.Z
   git push origin vX.Y.Z
   ```

The release workflow (`.github/workflows/release.yml`) then:

- fails if the changelog has no entry for the version;
- checks the code (`gofmt`, `go vet`, `go test`);
- builds `of-lang` for macOS and Linux, on amd64 and arm64;
- adds the tag `cli/vX.Y.Z`, which Go needs because the module is in
  the `cli` folder;
- publishes a GitHub release with the binaries, their checksums, and the
  changelog entry as its notes.

Then update `Formula/of-lang.rb` in
[openfjord/homebrew-tap](https://github.com/openfjord/homebrew-tap): set `url`
to the new tag's source archive and `sha256` to its checksum.
