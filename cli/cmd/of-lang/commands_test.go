// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// steps is the folder of the packages of the tutorial, one for each step.
const steps = "../../../docs/introduction/steps"

func stepDir(n string) string { return filepath.Join(steps, "step-"+n) }

// The commands of the tutorial give the output that its pages show. These
// tests change the folder, so they do not run in parallel.
func TestTutorialCommands(t *testing.T) {
	cases := []struct {
		step string
		args []string
		code int
		want string
	}{
		{"01", []string{"info"}, exitOK, `@acme/library 0.1.0
authors:  Ana Lima <ana@acme.example>
defines:  nothing yet
`},
		{"02", []string{"kinds"}, exitOK, `Book     A title the library holds. Copies of it may be lent.
Member   A person with a library card.
`},
		{"02", []string{"explain", "Book"}, exitOK, `Book (Kind)
  A title the library holds. Copies of it may be lent.
  examples:      Dune, The Hobbit
  not examples:  a magazine issue, which the library never lends
  fields:
    title    string    required
    pages    integer   required
    series   string    optional
`},
		{"03", []string{"explain", "Genre"}, exitOK, `Genre (ValueType)
  The shelf section a book is filed under.
  one of:  fiction, history, science, reference
`},
		{"03", []string{"validate", "Isbn", "978044101359"}, exitProblems, `✗ "978044101359" is not an Isbn: it must match ^[0-9]{13}$
`},
		{"03", []string{"validate", "Isbn", "9780441013593"}, exitOK, `✓ "9780441013593" is an Isbn
`},
		{"03", []string{"validate", "--", "Genre", "-poetry"}, exitProblems, `✗ "-poetry" is not a Genre: it must be one of fiction, history, science, reference
`},
		{"03", []string{"validate", "Genre", "poetry"}, exitProblems, `✗ "poetry" is not a Genre: it must be one of fiction, history, science, reference
`},
		{"04", []string{"explain", "Loan"}, exitOK, `Loan (Kind)
  One book lent to one member until a due date.
  fields:
    due          string    required
  links:
    lentBook     exactly 1   a Loan is for the book a Book
    borrowedBy   exactly 1   a Loan is borrowed by a Member
`},
		{"04", []string{"path", "Member", "Book"}, exitOK, "Member  —hasLoan→  Loan  —lentBook→  Book\n"},
		{"04", []string{"path", "Book", "Member"}, exitOK, "Book  ←lentBook—  Loan  —borrowedBy→  Member\n"},
		{"05", []string{"is-a", "ReferenceBook", "Book"}, exitOK, "yes: ReferenceBook extends Book\n"},
		{"05", []string{"is-a", "PremiumMember", "Borrower"}, exitOK, "yes: PremiumMember extends Member, and Borrower lists Member\n"},
		{"05", []string{"is-a", "Book", "ReferenceBook"}, exitProblems, "no: nothing makes a Book a ReferenceBook\n"},
		{"05", []string{"kinds", "--tree"}, exitOK, `Book
└─ ReferenceBook
Member
└─ PremiumMember
PartnerLibrary
Loan
Borrower = Member | PartnerLibrary
`},
		{"05", []string{"explain", "Borrower"}, exitOK, `Borrower (Kind)
  Anyone who can take a loan.
  one of:  Member, PartnerLibrary
`},
		{"06", []string{"check", "examples/busy-week.of.yaml"}, exitOK, "3 facts, 0 problems\n"},
		{"06", []string{"show", "loan/1"}, exitOK, `loan/1 is a Loan
  due: 2026-12-15
  loan/1 is for the book book/dune
  loan/1 is borrowed by member/ana
`},
		{"07", []string{"rules"}, exitOK, `referenceBookIsNotLent        A reference book must not be lent, because it stays in the building.
memberHoldsAtMostThreeLoans   A member must not hold more than three loans at once, unless they are a premium member.
sequelsDoNotLoop              A book must not be a sequel of itself, directly or through other books.
Loan: lentBook                exactly 1
Loan: borrowedBy              exactly 1
`},
		{"07", []string{"check", "examples/atlas-lent.of.yaml"}, exitProblems, `✗ referenceBookIsNotLent
  book/atlas is a reference book, so loan/2 must not lend it.
1 problem
`},
		{"08", []string{"show", "member/ana"}, exitOK, `member/ana is a Member
  name: Ana
  member/ana has loan loan/1
  member/ana has borrowed book/dune      (derived)
`},
		{"08", []string{"why", "member/ana", "hasBorrowed", "book/dune"}, exitOK, `member/ana has borrowed book/dune
  by memberHasBorrowedBook, because:
    loan/1 is borrowed by member/ana
    loan/1 is for the book book/dune
`},
		{"08", []string{"why", "member/ana", "Member"}, exitOK, `member/ana is a Member
  written at examples/busy-week.of.yaml:13:1
`},
		{"08", []string{"why", "member/ana", "hasBorrowed", "book/atlas", "--facts", "examples/atlas-lent.of.yaml"}, exitOK, `member/ana has borrowed book/atlas
  by memberHasBorrowedBook, because:
    loan/2 is borrowed by member/ana
    loan/2 is for the book book/atlas
`},
		{"08", []string{"why", "member/ana", "hasBorrowed", "book/atlas", "--facts", "examples/busy-week.of.yaml"}, exitProblems, "does not hold: member/ana has borrowed book/atlas\n"},
		{"09", []string{"test"}, exitOK, `✓ lendingAReferenceBook   rejected by referenceBookIsNotLent, as expected
1 passed, 0 failed
`},
		{"09", []string{"test", "--coverage"}, exitOK, `referenceBookIsNotLent        broken by 1 test, passed by none
memberHoldsAtMostThreeLoans   no tests
sequelsDoNotLoop              no tests
memberHasBorrowedBook         no tests
`},
		{"10", []string{"ask", "whoHasBorrowedDune"}, exitOK, `Which members have borrowed Dune?
  $member: member/ana
`},
		{"10", []string{"test"}, exitOK, `✓ lendingAReferenceBook     rejected by referenceBookIsNotLent, as expected
✓ whoHasBorrowedDune        answer matches
✓ whoHasBorrowedTheHobbit   answer matches
3 passed, 0 failed
`},
		{"10", []string{"test", "--coverage"}, exitOK, `referenceBookIsNotLent        broken by 1 test, passed by none
memberHoldsAtMostThreeLoans   no tests
sequelsDoNotLoop              no tests
memberHasBorrowedBook         derived by none, not derived by none, asked about by 2 questions
`},
		{"11", []string{"exports"}, exitOK, `kinds:       Book, ReferenceBook, Member, PremiumMember, Loan, Borrower
links:       lentBook, borrowedBy, hasBorrowed, sequelOf
valueTypes:  Genre, Isbn
`},
		{"11", []string{"deps"}, exitOK, "depends on no package\n"},
		{"01", []string{"kinds", "--tree"}, exitOK, "no kinds yet\n"},
		{"01", []string{"exports"}, exitOK, "exports nothing\n"},
		{"06", []string{"rules"}, exitOK, "Loan: lentBook     exactly 1\nLoan: borrowedBy   exactly 1\n"},
	}
	for _, c := range cases {
		args := append([]string{"-C", stepDir(c.step)}, c.args...)
		code, out := runTool(t, args...)
		if code != c.code || out != c.want {
			t.Errorf("step %s: of-lang %s: exit %d, want %d; output:\n%s\nwant:\n%s", c.step, strings.Join(c.args, " "), code, c.code, out, c.want)
		}
	}
}

// A command that cannot run says why, and exits with 2.
func TestCommandErrors(t *testing.T) {
	cases := []struct {
		dir  string
		args []string
		want string
	}{
		{stepDir("02"), []string{"explain", "Shelf"}, "Shelf is not a Kind or a ValueType of the package or its dependencies"},
		{stepDir("03"), []string{"validate", "Book", "x"}, "Book is not a ValueType of the package or its dependencies"},
		{stepDir("08"), []string{"show", "book/atlas"}, "book/atlas is only in examples/atlas-lent.of.yaml, which the rules reject; use --facts examples/atlas-lent.of.yaml"},
		{stepDir("08"), []string{"show", "book/emma"}, "book/emma is not a fact in the files of facts in examples/"},
		{stepDir("08"), []string{"why", "member/ana", "hasBorrowed"}, "hasBorrowed is a link, so why needs the object too"},
		{stepDir("08"), []string{"why", "member/ana", "Genre"}, "Genre is a ValueType; why takes a link or a kind"},
		{stepDir("10"), []string{"ask", "whoIsLate"}, "no question in tests/ is named whoIsLate"},
		{stepDir("02"), []string{"info", "--tree"}, "info does not take --tree"},
		{stepDir("06"), []string{"check", "examples/busy-week.of.yaml", "."}, "check takes package folders, or one file of facts"},
		{stepDir("01"), []string{"init", "-y"}, "is already a package: it has package.yaml"},
		{os.TempDir(), []string{"info"}, "no package.yaml in . or a folder above it; of-lang init makes one"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		code, err := run(append([]string{"-C", c.dir}, c.args...), strings.NewReader(""), &out)
		if code != exitBroken || err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("of-lang %s: exit %d, error %v; want %q", strings.Join(c.args, " "), code, err, c.want)
		}
	}
}

func TestCheckFactsWithACountProblem(t *testing.T) {
	dir := writeLibrary(t, [3]string{"examples/busy-week.of.yaml", "    lentBook: book/dune\n", ""},
		[3]string{"examples/busy-week.of.yaml", "use: [Book, Member, Loan, lentBook, borrowedBy]", "use: [Book, Member, Loan, borrowedBy]"})
	code, out := runTool(t, "-C", dir, "check", "examples/busy-week.of.yaml")
	want := "✗ loan/1 must have exactly 1 lentBook, and has 0\n1 problem\n"
	if code != exitProblems || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
	// From another folder, the file finds its package.
	code, out = runTool(t, "check", filepath.Join(dir, "examples", "busy-week.of.yaml"))
	if code != exitProblems || !strings.HasSuffix(out, "1 problem\n") {
		t.Errorf("from another folder: exit %d, output:\n%s", code, out)
	}
}

func TestCheckFactsWithABrokenFile(t *testing.T) {
	dir := writeLibrary(t, [3]string{"examples/busy-week.of.yaml", "kind: Member", "kind: Reader"})
	code, out := runTool(t, "-C", dir, "check", "examples/busy-week.of.yaml")
	if code != exitProblems || !strings.Contains(out, "✗ examples/busy-week.of.yaml:11:1: Reader is not defined in this file or imported (FL9)\n") || !strings.HasSuffix(out, "\n2 problems\n") {
		t.Errorf("exit %d, output:\n%s", code, out)
	}
}

func TestCommandsInASubfolder(t *testing.T) {
	code, out := runTool(t, "-C", filepath.Join(stepDir("06"), "examples"), "show", "book/dune")
	want := `book/dune is a Book
  title: Dune
  isbn: 9780441013593
  pages: 412
  genre: fiction                        (default)
  loan/1 is for the book book/dune
`
	if code != exitOK || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
}

func TestTestOutput(t *testing.T) {
	const tests = "tests/loans.of.yaml"
	dir := writeLibrary(t, [3]string{tests, "$member: [member/ana]", "$member: [member/ben]"},
		[3]string{tests, "      - { link: hasBorrowed, from: member/ana, to: book/dune }\n\nanaBorrowsNothing", "      - { link: hasBorrowed, from: member/ana, to: book/dune }\n      - { link: hasBorrowed, from: member/ana, to: book/emma }\n      - { link: hasBorrowed, from: loan/1, to: book/emma }\n\nanaBorrowsNothing"})
	code, out := runTool(t, "-C", dir, "test")
	want := `✗ anaBorrowsDune       expected derived, but not: member/ana has borrowed book/emma
                       expected derived, but not: loan/1 has borrowed book/emma
✓ anaBorrowsNothing    derived as expected
✗ whoHasBorrowedDune   $member: expected [member/ben], got [member/ana]
1 passed, 2 failed
`
	if code != exitProblems || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
}

func TestCoverage(t *testing.T) {
	const defs, tests = "defs/library.of.yaml", "tests/loans.of.yaml"
	dir := writeLibrary(t,
		[3]string{defs, "memberHasBorrowedBook:", `loanHasABook:
  is: Constraint
  says: A loan must not lend a book with no title.
  match:
    - kind: { name: Loan, as: $loan }
    - kind: { name: Book, as: $book }
    - link: lentBook
      from: $loan
      to:   $book
  filter:
    - node: $book
      field: title
      equals:
        value: ""
  message: "{$loan} lends a book with no title."

memberHasBorrowedBook:`},
		[3]string{tests, "use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]", "use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed, loanHasABook]"},
		[3]string{tests, "anaBorrowsNothing:", `untitled:
  is: Test
  says: A loan lends a book with no title.
  facts:
    - name: book/x
      kind: Book
      fields: { title: "" }
    - name: loan/1
      kind: Loan
      links:
        lentBook: book/x
  expect:
    rejected: [loanHasABook]

anaBorrowsNothing:`})
	code, out := runTool(t, "-C", dir, "test", "--coverage")
	want := `loanHasABook            broken by 1 test, passed by 1 test
memberHasBorrowedBook   derived by 1 test, not derived by 1 test, asked about by 1 question
`
	if code != exitOK || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
}

func TestInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "acme", "library")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code, err := run([]string{"-C", dir, "init"}, strings.NewReader("\n\nAna Lima <ana@acme.example>, Ben Okafor\n\n"), &out)
	if err != nil || code != exitOK {
		t.Fatalf("init: exit %d, %v, output:\n%s", code, err, out.String())
	}
	if !strings.HasPrefix(out.String(), "package name: (@acme/library) version: (0.1.0) ") || !strings.HasSuffix(out.String(), "rdf namespace: (library) made package.yaml, defs/, examples/ and tests/\n") {
		t.Errorf("init asked:\n%s", out.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "package.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want := `package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
  - Ben Okafor
rdfNamespace: library
`
	if string(data) != want {
		t.Errorf("package.yaml:\n%s\nwant:\n%s", data, want)
	}
	for _, sub := range []string{"defs", "examples", "tests"} {
		if info, err := os.Stat(filepath.Join(dir, sub)); err != nil || !info.IsDir() {
			t.Errorf("init did not make %s/", sub)
		}
	}
	if code, out := runTool(t, "check", dir); code != exitOK || out != "ok\n" {
		t.Errorf("check: exit %d, output:\n%s", code, out)
	}
}

func TestInitWithDefaults(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Acme Corp", "My_Library")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Setenv("USER", "ana")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(dir, "no-such-config"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	code, out := runTool(t, "-C", dir, "init", "-y")
	if code != exitOK || out != "made package.yaml, defs/, examples/ and tests/\n" {
		t.Fatalf("init -y: exit %d, output:\n%s", code, out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "package.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want := "package: \"@acme-corp/my-library\"\nversion: 0.1.0\nauthors:\n  - ana\nrdfNamespace: my-library\n"
	if string(data) != want {
		t.Errorf("package.yaml:\n%s\nwant:\n%s", data, want)
	}
}

func TestDeps(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "library"), os.DirFS(stepDir("11"))); err != nil {
		t.Fatal(err)
	}
	loans := filepath.Join(root, "loans")
	files := map[string]string{
		"package.yaml": "package: \"@acme/loans\"\nversion: 0.1.0\nauthors:\n  - Ben Okafor\nrdfNamespace: loans\ndependsOn:\n  \"@acme/library\": ^0.1\n",
		"defs/loans.of.yaml": `import:
  - from: pkg:@acme/library
    use: [Book, Member]

Shelf:
  is: Kind
  definition: A shelf that holds books.

holdsBook:
  is: Link
  from: Shelf
  to: Book
  reads: "{from} holds {to}"
  definition: The shelf holds the book.

keptBy:
  is: Link
  from: Shelf
  to: Member
  reads: "{from} is kept by {to}"
  definition: The member who keeps the shelf.
`,
	}
	for name, text := range files {
		path := filepath.Join(loans, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"deps"}, "@acme/library ^0.1   uses Book, Member\n"},
		{[]string{"info"}, "@acme/loans 0.1.0\nauthors:     Ben Okafor\ndepends on:  @acme/library ^0.1\ndefines:     1 kind, 2 links\n"},
		{[]string{"explain", "Book"}, "Book (Kind)\n  A title the library holds. Copies of it may be lent.\n  examples:      Dune, The Hobbit\n  not examples:  a magazine issue, which the library never lends\n  fields:\n    title    string    required\n    pages    integer   required\n    series   string    optional\n    isbn     Isbn      required\n    genre    Genre     default fiction\n"},
	} {
		code, out := runTool(t, append([]string{"-C", loans}, c.args...)...)
		if code != exitOK || out != c.want {
			t.Errorf("of-lang %s: exit %d, output:\n%s\nwant:\n%s", strings.Join(c.args, " "), code, out, c.want)
		}
	}
}

func TestJSONOutput(t *testing.T) {
	for _, c := range []struct {
		step string
		args []string
		key  string
	}{
		{"01", []string{"info"}, "package"},
		{"05", []string{"kinds", "--tree"}, "unions"},
		{"05", []string{"kinds"}, "kinds"},
		{"04", []string{"explain", "Loan"}, "links"},
		{"03", []string{"explain", "Isbn"}, "allows"},
		{"03", []string{"validate", "Isbn", "1"}, "reasons"},
		{"04", []string{"path", "Member", "Book"}, "paths"},
		{"05", []string{"is-a", "ReferenceBook", "Book"}, "because"},
		{"07", []string{"rules"}, "rules"},
		{"07", []string{"check", "examples/atlas-lent.of.yaml"}, "rejected"},
		{"08", []string{"show", "member/ana"}, "facts"},
		{"08", []string{"why", "member/ana", "hasBorrowed", "book/dune"}, "because"},
		{"10", []string{"ask", "whoHasBorrowedDune"}, "answers"},
		{"10", []string{"test", "--coverage"}, "rules"},
		{"11", []string{"exports"}, "valueTypes"},
		{"11", []string{"deps"}, "dependsOn"},
	} {
		_, out := runTool(t, append([]string{"-C", stepDir(c.step), "--format", "json"}, c.args...)...)
		var v map[string]any
		if err := json.Unmarshal([]byte(out), &v); err != nil {
			t.Errorf("of-lang %s: not JSON: %v\n%s", strings.Join(c.args, " "), err, out)
			continue
		}
		if _, ok := v[c.key]; !ok {
			t.Errorf("of-lang %s: no %s in\n%s", strings.Join(c.args, " "), c.key, out)
		}
	}
}
