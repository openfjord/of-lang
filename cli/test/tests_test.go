// SPDX-License-Identifier: Apache-2.0

package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openfjord/of-lang/cli/internal/controller"
)

// The files of a small package: a book, a member and a loan, as in the
// tutorial.
var library = map[string]string{
	"package.yaml": `package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
`,
	"defs/library.of.yaml": `Book:
  is: Kind
  definition: A title the library holds.
  fields:
    title: { type: string }

Member:
  is: Kind
  definition: A person with a library card.

Loan:
  is: Kind
  definition: One book lent to one member.
  links:
    lentBook: exactly 1

lentBook:
  is: Link
  from: Loan
  to: Book
  reads: "{from} is for {to}"
  definition: The book that the loan lends out.

borrowedBy:
  is: Link
  from: Loan
  to: Member
  reads: "{from} is borrowed by {to}"
  definition: The member who took the book home.

hasBorrowed:
  is: Link
  from: Member
  to: Book
  reads: "{from} has borrowed {to}"
  definition: The member took the book home on a loan.

memberHasBorrowedBook:
  is: Rule
  type: derivative
  says: A member has borrowed each book that one of their loans lends.
  match:
    - kind: { name: Member, as: $member }
    - kind: { name: Book, as: $book }
    - kind: { name: Loan, as: $loan }
    - link: borrowedBy
      from: $loan
      to:   $member
    - link: lentBook
      from: $loan
      to:   $book
  derive:
    - link: hasBorrowed
      from: $member
      to:   $book
`,
	"examples/busy-week.of.yaml": `import:
  - from: file:../defs/library.of.yaml
    use: [Book, Member, Loan, lentBook, borrowedBy]

book/dune:
  is: Fact
  kind: Book
  fields:
    title: Dune

member/ana:
  is: Fact
  kind: Member

loan/1:
  is: Fact
  kind: Loan
  links:
    lentBook: book/dune
    borrowedBy: member/ana
`,
	"tests/loans.of.yaml": `import:
  - from: file:../defs/library.of.yaml
    use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]

anaBorrowsDune:
  is: Test
  says: Ana borrows Dune, so she has borrowed it.
  facts:
    - name: book/dune
      kind: Book
      fields: { title: Dune }
    - name: member/ana
      kind: Member
    - name: loan/1
      kind: Loan
      links:
        lentBook: book/dune
        borrowedBy: member/ana
  expect:
    derived:
      - { link: hasBorrowed, from: member/ana, to: book/dune }

anaBorrowsNothing:
  is: Test
  says: Ana has no loan, so she has borrowed nothing. The facts of the other test do not count here.
  facts:
    - name: member/ana
      kind: Member
    - name: book/dune
      kind: Book
      fields: { title: Dune }
  expect:
    notDerived:
      - { link: hasBorrowed, from: member/ana, to: book/dune }

whoHasBorrowedDune:
  is: Test
  says: Ana borrows Dune, so only Ana has borrowed Dune.
  facts:
    - name: book/dune
      kind: Book
      fields: { title: Dune }
    - name: member/ana
      kind: Member
    - name: loan/1
      kind: Loan
      links:
        lentBook: book/dune
        borrowedBy: member/ana
  expect:
    matches:
      - match:
          - kind: { name: Member, as: $member }
          - link: hasBorrowed
            from: $member
            to:   book/dune
        are:
          - $member: member/ana
`,
}

// removed, as the new text of a whole file, removes the file.
const removed = "\x00removed"

// writeLibrary writes the library package to a temporary folder, with each
// change applied: a replacement of one text in one file, or a whole new file
// when old is empty. A file name that ends in / is a folder with no files.
func writeLibrary(t *testing.T, changes ...[3]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "library")
	files := map[string]string{}
	for k, v := range library {
		files[k] = v
	}
	for _, c := range changes {
		file, old, replacement := c[0], c[1], c[2]
		if old == "" && replacement == removed {
			delete(files, file)
			continue
		}
		if old == "" {
			files[file] = replacement
			continue
		}
		if !strings.Contains(files[file], old) {
			t.Fatalf("%s does not contain %q", file, old)
		}
		files[file] = strings.Replace(files[file], old, replacement, 1)
	}
	for name, text := range files {
		path := filepath.Join(dir, name)
		if strings.HasSuffix(name, "/") {
			// A folder with no files.
			if err := os.MkdirAll(path, 0o750); err != nil {
				t.Fatalf("make %s: %v", name, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatalf("make %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

// noMatch is a constraint rule with no match: it looks at all the facts at
// once.
const noMatch = `atLeastOneBook:
  is: Rule
  type: constraint
  says: The library must hold one book or more.
  filter:
    - count:
        match:
          - kind: { name: Book }
      is below:
        value: 1
  message: The library must hold one book or more.
`

func TestLibraryPasses(t *testing.T) {
	t.Parallel()
	dir := writeLibrary(t)
	if code, out := runTool(t, "check", dir); code != controller.ExitOK || out != "ok\n" {
		t.Errorf("check: exit %d, output:\n%s", code, out)
	}
	if code, out := runTool(t, "test", dir); code != controller.ExitOK || !strings.HasSuffix(out, "3 passed, 0 failed\n") {
		t.Errorf("test: exit %d, output:\n%s", code, out)
	}
}

func TestPackageWithNothingYet(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "library")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.yaml"), []byte(library["package.yaml"]), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out := runTool(t, "check", dir); code != controller.ExitOK || out != "ok\n" {
		t.Errorf("a package with only a manifest: exit %d, output:\n%s", code, out)
	}
}

func TestTestsAndExamples(t *testing.T) {
	t.Parallel()
	const manifest, defs, facts, tests = "package.yaml", "defs/library.of.yaml", "examples/busy-week.of.yaml", "tests/loans.of.yaml"
	cases := []struct {
		name    string
		change  [3]string
		command string
		want    string
	}{
		{
			name: "authors written out in full", change: [3]string{manifest, "  - Ana Lima <ana@acme.example>\n", "  - name: Ana Lima\n    email: ana@acme.example\n    url: https://acme.example/ana\n  - Ben Okafor (https://acme.example/ben)\n"},
			command: "check", want: "ok",
		},
		{
			name: "owner in place of authors", change: [3]string{manifest, "authors:\n  - Ana Lima <ana@acme.example>\n", "owner: library\n"},
			command: "check", want: "the manifest needs authors: (PK4)",
		},
		{
			name: "no authors", change: [3]string{manifest, "  - Ana Lima <ana@acme.example>\n", "  []\n"},
			command: "check", want: "authors lists one author or more (PK17)",
		},
		{
			name: "author without a name", change: [3]string{manifest, "Ana Lima <ana@acme.example>", "<ana@acme.example>"},
			command: "check", want: "must be a name, then an optional <email>, then an optional (web address) (PK17)",
		},
		{
			name: "author with a bad email", change: [3]string{manifest, "<ana@acme.example>", "<ana>"},
			command: "check", want: `"ana" is not an email address (PK17)`,
		},
		{
			name: "author with an unknown key", change: [3]string{manifest, "  - Ana Lima <ana@acme.example>\n", "  - name: Ana Lima\n    role: editor\n"},
			command: "check", want: "role is not allowed here; allowed: [name email url] (PK17)",
		},
		{
			name: "fact statement in a test file", change: [3]string{tests, "anaBorrowsNothing:", "member/ben:\n  is: Fact\n  kind: Member\n\nanaBorrowsNothing:"},
			command: "test", want: "member/ben is a Fact; in tests/, a fact goes under facts: of the test that uses it, and a file of facts goes in examples/ (FL4)",
		},
		{
			name: "test in a file of facts", change: [3]string{facts, "member/ana:", "aTest:\n  is: Test\n  says: A test.\n  expect: {}\n\nmember/ana:"},
			command: "check", want: "aTest is a Test; those belong in tests/, and a file of facts holds only facts (FL4)",
		},
		{
			name: "fact of a test that says is", change: [3]string{tests, "    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - name: member/ana\n      is: Fact\n      kind: Member\n    - name: loan/1"},
			command: "test", want: "a fact under facts needs no is:; everything under facts is a fact (TS19)",
		},
		{
			name: "fact of a test without a name", change: [3]string{tests, "    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - kind: Member\n    - name: loan/1"},
			command: "test", want: "a fact under facts needs name: (TS19)",
		},
		{
			name: "two facts of a test with one name", change: [3]string{tests, "    - name: loan/1", "    - name: member/ana\n      kind: Member\n    - name: loan/1"},
			command: "test", want: "member/ana is already a fact of anaBorrowsDune (TS19)",
		},
		{
			name: "link to a fact of another test", change: [3]string{tests, "  expect:\n    notDerived:", "    - name: loan/2\n      kind: Loan\n      links:\n        lentBook: book/dune\n        borrowedBy: member/ben\n  expect:\n    notDerived:"},
			command: "test", want: "member/ben is not a fact of anaBorrowsNothing (FC5)",
		},
		{
			name: "pattern that finds another row", change: [3]string{tests, "          - $member: member/ana\n", "          - $member: member/ben\n"},
			command: "test", want: "expected a match with $member: member/ben, but there is none\n",
		},
		{
			name: "pattern that finds a row it does not list", change: [3]string{tests, "        are:\n          - $member: member/ana\n", "        are: []\n"},
			command: "test", want: "matched unexpectedly: $member: member/ana",
		},
		{
			name: "pattern that unless leaves with no rows", change: [3]string{tests, "        are:\n          - $member: member/ana\n", "        unless:\n          - node: $member\n            equals:\n              value: member/ana\n        are: []\n"},
			command: "test", want: "3 passed, 0 failed",
		},
		{
			name: "pattern with a filter", change: [3]string{tests, "        are:\n", "        filter:\n          - node: $member\n            does not equal:\n              value: member/ben\n        are:\n"},
			command: "test", want: "3 passed, 0 failed",
		},
		{
			name: "pattern with two variables", change: [3]string{tests, "            to:   book/dune\n        are:\n          - $member: member/ana\n", "            to:   $book\n          - kind: { name: Book, as: $book }\n        are:\n          - { $member: member/ana, $book: book/dune }\n"},
			command: "test", want: "3 passed, 0 failed",
		},
		{
			name: "pattern without are", change: [3]string{tests, "        are:\n          - $member: member/ana\n", ""},
			command: "test", want: "a pattern under matches needs are: with the rows that it must find, or are: [] (TS21)",
		},
		{
			name: "row with a name that is not a variable", change: [3]string{tests, "- $member: member/ana", "- $reader: member/ana"},
			command: "test", want: "$reader is not a variable of the match; a row gives each of $member (TS9)",
		},
		{
			name: "row without a variable", change: [3]string{tests, "            to:   book/dune\n        are:\n", "            to:   $book\n          - kind: { name: Book, as: $book }\n        are:\n"},
			command: "test", want: "the row gives no $book; a row gives each variable of the match (TS9)",
		},
		{
			name: "pattern with an id that is not a fact of the test", change: [3]string{tests, "to:   book/dune", "to:   book/emma"},
			command: "test", want: "book/emma is not a kind, and not a fact of whoHasBorrowedDune (TS6)",
		},
		{
			name: "pattern with a key of a rule", change: [3]string{tests, "        are:\n", "        message: Ana.\n        are:\n"},
			command: "test", want: "message is not allowed here; allowed: [match filter unless are] (TS21)",
		},
		{
			name: "matches that is not a list", change: [3]string{tests, "    matches:\n      - match:", "    matches:\n      x:\n      - match:"},
			command: "test", want: "(TS21)",
		},
		{
			name: "matches in a test with no facts", change: [3]string{tests, "anaBorrowsDune:", "noFacts:\n  is: Test\n  says: No facts.\n  expect:\n    matches: []\n\nanaBorrowsDune:"},
			command: "test", want: "a test with no facts lists only terms, and no matches (TS15)",
		},
		{
			name: "question", change: [3]string{tests, "whoHasBorrowedDune:\n  is: Test", "whoHasBorrowedDune:\n  is: Question"},
			command: "test", want: "whoHasBorrowedDune says is: Question; a statement in tests/ is a Test, and a test pins what a pattern finds with expect: matches: (FL4)",
		},
		{
			name: "rule without a type", change: [3]string{defs, "  is: Rule\n  type: derivative\n", "  is: Rule\n"},
			command: "check", want: "rule memberHasBorrowedBook needs type: constraint or derivative (FL21)",
		},
		{
			name: "rule of an unknown type", change: [3]string{defs, "type: derivative", "type: inference"},
			command: "check", want: `the type of rule memberHasBorrowedBook is constraint or derivative, not "inference" (FL21)`,
		},
		{
			name: "constraint rule with derive", change: [3]string{defs, "type: derivative", "type: constraint"},
			command: "check", want: "a constraint adds no facts, so it has no derive (CN13)",
		},
		{
			name: "derivative rule with a message", change: [3]string{defs, "  derive:\n", "  message: x\n  derive:\n"},
			command: "check", want: "a derivative rejects nothing, so it has no message (DV16)",
		},
		{
			name: "derivative as an entry type", change: [3]string{defs, "  is: Rule\n  type: derivative\n", "  is: Derivative\n"},
			command: "check", want: "memberHasBorrowedBook says is: Derivative; a constraint or a derivative is a Rule, with is: Rule and type: derivative (FL1)",
		},
		{
			name: "rejected that names a derivative rule", change: [3]string{"tests/rejected.of.yaml", "", "import:\n  - from: file:../defs/library.of.yaml\n    use: [Member, memberHasBorrowedBook]\n\nanaIsAMember:\n  is: Test\n  says: Ana is a member.\n  facts:\n    - name: member/ana\n      kind: Member\n  expect:\n    rejected: [memberHasBorrowedBook]\n"},
			command: "test", want: "memberHasBorrowedBook is a derivative rule; rejected names constraint rules and counts (TS3)",
		},
		{
			name: "constraint rule with no match", change: [3]string{defs, "memberHasBorrowedBook:", noMatch + "\nmemberHasBorrowedBook:"},
			command: "check", want: "ok",
		},
		{
			name: "constraint rule with no match and no filter", change: [3]string{defs, "memberHasBorrowedBook:", "aRule:\n  is: Rule\n  type: constraint\n  says: Nothing.\n  message: Nothing.\n\nmemberHasBorrowedBook:"},
			command: "check", want: "constraint aRule has no match, so it needs filter: (CN20)",
		},
		{
			name: "constraint rule with no match and a placeholder", change: [3]string{defs, "memberHasBorrowedBook:", strings.Replace(noMatch, "message: The library must hold one book or more.", `message: "{$book} must exist."`, 1) + "\nmemberHasBorrowedBook:"},
			command: "check", want: "the message names {$book}, but a constraint with no match has no variables; its message has no placeholders (CN20)",
		},
		{
			name: "kind item with no as in a match", change: [3]string{defs, "    - kind: { name: Member, as: $member }\n    - kind: { name: Book, as: $book }\n    - kind: { name: Loan, as: $loan }\n", "    - kind: { name: Member, as: $member }\n    - kind: { name: Book, as: $book }\n    - kind: { name: Loan, as: $loan }\n    - kind: { name: Member }\n"},
			command: "check", want: "a kind item needs as:, unless it is in a nested block with no link items",
		},
		{
			name: "kind item with no as in a nested block with links", change: [3]string{defs, "memberHasBorrowedBook:", strings.Replace(noMatch, "          - kind: { name: Book }\n", "          - kind: { name: Book }\n          - kind: { name: Loan, as: $loan }\n          - link: lentBook\n            from: $loan\n            to:   Book\n", 1) + "\nmemberHasBorrowedBook:"},
			command: "check", want: "a kind item needs as:, unless it is in a nested block with no link items",
		},
		{
			name: "derivative rule with no match", change: [3]string{defs, "  match:\n    - kind: { name: Member, as: $member }\n    - kind: { name: Book, as: $book }\n    - kind: { name: Loan, as: $loan }\n    - link: borrowedBy\n      from: $loan\n      to:   $member\n    - link: lentBook\n      from: $loan\n      to:   $book\n", ""},
			command: "check", want: "match: is missing (DV19)",
		},
		{
			name: "file of facts with an unknown kind", change: [3]string{facts, "kind: Member", "kind: Reader"},
			command: "check", want: "busy-week.of.yaml:11:1: Reader is not defined in this file or imported (FL9)",
		},
		{
			name: "file of facts with a bad link", change: [3]string{facts, "borrowedBy: member/ana", "borrowedBy: member/ben"},
			command: "check", want: "member/ben is not a fact in this file (FC5)",
		},
		{
			name: "another folder at the top", change: [3]string{"notes/todo.of.yaml", "", "x: 1\n"},
			command: "check", want: "the top level of a package holds only the manifest, the lock file, defs/, docs/, examples/ and tests/ (PK1)",
		},
		{
			name: "file of facts that is not in the language", change: [3]string{"examples/notes.txt", "", "notes\n"},
			command: "check", want: "files in defs/, examples/ and tests/ end in .of.yaml, .of.yml or .of.json (FL15)",
		},
		{
			name: "fact in defs", change: [3]string{defs, "Member:", "member/ben:\n  is: Fact\n  kind: Member\n\nMember:"},
			command: "check", want: "member/ben is a Fact; those belong in examples/ (FL4)",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := writeLibrary(t, c.change)
			code, out := runTool(t, c.command, dir)
			wantCode := controller.ExitProblems
			if c.want == "ok" || strings.HasSuffix(c.want, " 0 failed") {
				wantCode = controller.ExitOK
			}
			if code != wantCode || !strings.Contains(out, c.want) {
				t.Errorf("%s: exit %d, want %d and %q in output:\n%s", c.command, code, wantCode, c.want, out)
			}
		})
	}
}

// A constraint rule with no match looks at all the facts of a test at once:
// it breaks once when its filter holds, and not at all when it does not.
func TestConstraintWithNoMatch(t *testing.T) {
	t.Parallel()
	dir := writeLibrary(t,
		[3]string{"defs/library.of.yaml", "memberHasBorrowedBook:", noMatch + "\nmemberHasBorrowedBook:"},
		[3]string{"tests/no-books.of.yaml", "", `import:
  - from: file:../defs/library.of.yaml
    use: [Member, atLeastOneBook]

noBooks:
  is: Test
  says: The library has a member and no book.
  facts:
    - name: member/ana
      kind: Member
  expect:
    rejected: [atLeastOneBook]
`},
		[3]string{"tests/terms.of.yaml", "", `import:
  - from: file:../defs/library.of.yaml
    use: [Member, hasBorrowed]

aMemberCanBorrow:
  is: Test
  says: A test with no facts is about terms, so the rule with no match does not check it.
  expect:
    derived:
      - kind: Member
        can have: hasBorrowed
`})
	code, out := runTool(t, "test", dir)
	if code != controller.ExitOK || !strings.Contains(out, "✓ noBooks") || !strings.Contains(out, "✓ aMemberCanBorrow") || !strings.HasSuffix(out, "5 passed, 0 failed\n") {
		t.Errorf("test: exit %d, output:\n%s", code, out)
	}
	code, out = runTool(t, "run", filepath.Join(dir, "examples", "busy-week.of.yaml"))
	if code != controller.ExitOK {
		t.Errorf("run of a file with a book: exit %d, output:\n%s", code, out)
	}
}
