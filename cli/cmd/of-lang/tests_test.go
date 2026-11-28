// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
  reads: "{from} is for the book {to}"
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
  is: Derivative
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
  is: Question
  asks: Which members have borrowed Dune?
  given: file:../examples/busy-week.of.yaml
  match:
    - kind: { name: Member, as: $member }
    - link: hasBorrowed
      from: $member
      to:   book/dune
  expect:
    $member: [member/ana]
`,
}

// writeLibrary writes the library package to a temporary folder, with each
// change applied: a replacement of one text in one file, or a whole new file
// when old is empty.
func writeLibrary(t *testing.T, changes ...[3]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "library")
	files := map[string]string{}
	for k, v := range library {
		files[k] = v
	}
	for _, c := range changes {
		file, old, replacement := c[0], c[1], c[2]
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
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatalf("make %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

func TestLibraryPasses(t *testing.T) {
	t.Parallel()
	dir := writeLibrary(t)
	if code, out := runTool(t, "check", dir); code != exitOK || out != "ok\n" {
		t.Errorf("check: exit %d, output:\n%s", code, out)
	}
	if code, out := runTool(t, "test", dir); code != exitOK || !strings.HasSuffix(out, "3 passed, 0 failed\n") {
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
	if code, out := runTool(t, "check", dir); code != exitOK || out != "ok\n" {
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
			name: "question without given", change: [3]string{tests, "  given: file:../examples/busy-week.of.yaml\n", ""},
			command: "test", want: "question whoHasBorrowedDune needs given: file: and a file of facts in examples/, or a list of facts (TS20)",
		},
		{
			name: "question given a test file", change: [3]string{tests, "file:../examples/busy-week.of.yaml", "file:loans.of.yaml"},
			command: "test", want: `given: is file: and the path of a file of facts in the examples/ folder of the package, or a list of facts, not "file:loans.of.yaml" (TS20)`,
		},
		{
			name: "question given its own facts", change: [3]string{tests, "  given: file:../examples/busy-week.of.yaml\n", "  given:\n    - name: book/dune\n      kind: Book\n      fields: { title: Dune }\n    - name: member/ana\n      kind: Member\n    - name: loan/1\n      kind: Loan\n      links:\n        lentBook: book/dune\n        borrowedBy: member/ana\n"},
			command: "test", want: "3 passed, 0 failed",
		},
		{
			name: "question given its own facts, with another answer", change: [3]string{tests, "  given: file:../examples/busy-week.of.yaml\n", "  given:\n    - name: book/dune\n      kind: Book\n      fields: { title: Dune }\n    - name: member/ana\n      kind: Member\n    - name: loan/1\n      kind: Loan\n      links:\n        lentBook: book/dune\n        borrowedBy: member/ana\n    - name: member/ben\n      kind: Member\n    - name: loan/2\n      kind: Loan\n      links:\n        lentBook: book/dune\n        borrowedBy: member/ben\n"},
			command: "test", want: "$member: expected [member/ana], got [member/ana, member/ben]",
		},
		{
			name: "question given a fact that says is", change: [3]string{tests, "  given: file:../examples/busy-week.of.yaml\n", "  given:\n    - name: member/ana\n      is: Fact\n      kind: Member\n"},
			command: "test", want: "a fact under given needs no is:; everything under given is a fact (TS19)",
		},
		{
			name: "question given a link to a fact it does not have", change: [3]string{tests, "  given: file:../examples/busy-week.of.yaml\n", "  given:\n    - name: loan/1\n      kind: Loan\n      links:\n        lentBook: book/dune\n"},
			command: "test", want: "book/dune is not a fact of whoHasBorrowedDune (FC5)",
		},
		{
			name: "question given its own facts, with an id that is not one", change: [3]string{tests, "  given: file:../examples/busy-week.of.yaml\n", "  given:\n    - name: member/ana\n      kind: Member\n"},
			command: "test", want: "book/dune is not a kind, and not a fact given to whoHasBorrowedDune (TS6)",
		},
		{
			name: "question given a map", change: [3]string{tests, "  given: file:../examples/busy-week.of.yaml\n", "  given: { file: x }\n"},
			command: "test", want: "of the package, or a list of facts (TS20)",
		},
		{
			name: "question with an id that is not a fact", change: [3]string{tests, "to:   book/dune", "to:   book/emma"},
			command: "test", want: "book/emma is not a kind, and not a fact in file:../examples/busy-week.of.yaml (TS6)",
		},
		{
			name: "question with an id that is another fact", change: [3]string{facts, "book/dune:", "book/emma:\n  is: Fact\n  kind: Book\n  fields:\n    title: Emma\n\nbook/dune:"},
			command: "test", want: "3 passed, 0 failed",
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
			wantCode := exitProblems
			if c.want == "ok" || strings.HasSuffix(c.want, " 0 failed") {
				wantCode = exitOK
			}
			if code != wantCode || !strings.Contains(out, c.want) {
				t.Errorf("%s: exit %d, want %d and %q in output:\n%s", c.command, code, wantCode, c.want, out)
			}
		})
	}
}
