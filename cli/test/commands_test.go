// SPDX-License-Identifier: Apache-2.0

package test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openfjord/of-lang/cli/internal/controller"
	"github.com/openfjord/of-lang/cli/internal/operator"
)

// steps is the folder of the packages of the tutorial, one for each step.
const steps = "../../docs/introduction/steps"

func findStepDir(n string) string {
	return filepath.Join(steps, "step-"+n)
}

// The commands of the tutorial give the output that its pages show. These
// tests change the folder, so they do not run in parallel.
func TestTutorialCommands(t *testing.T) {
	cases := []struct {
		step string
		args []string
		code int
		want string
	}{
		{"01", []string{"pkg", "info"}, controller.ExitOK, `@acme/library 0.1.0
authors:  Ana Lima <ana@acme.example>
defines:  nothing yet
exports:  nothing
`},
		{"02", []string{"explain"}, controller.ExitOK, `Book     A title the library holds. Copies of it may be lent.
Member   A person with a library card.
`},
		{"02", []string{"explain", "Book"}, controller.ExitOK, `Book (Kind)
  A title the library holds. Copies of it may be lent.
  examples:      Dune, The Hobbit
  not examples:  a magazine issue, which the library never lends
  fields:
    title    string    required
    pages    integer   required
    series   string    optional
`},
		{"03", []string{"explain", "Genre"}, controller.ExitOK, `Genre (ValueType)
  The shelf section a book is filed under.
  one of:  fiction, history, science, reference
`},
		{"03", []string{"explain", "Isbn", "--value", "978044101359"}, controller.ExitProblems, `✗ "978044101359" is not an Isbn: it must match ^[0-9]{13}$
`},
		{"03", []string{"explain", "Isbn", "--value", "9780441013593"}, controller.ExitOK, `✓ "9780441013593" is an Isbn
`},
		{"03", []string{"explain", "Genre", "--value=-poetry"}, controller.ExitProblems, `✗ "-poetry" is not a Genre: it must be one of fiction, history, science, reference
`},
		{"03", []string{"explain", "Genre", "--value", "poetry"}, controller.ExitProblems, `✗ "poetry" is not a Genre: it must be one of fiction, history, science, reference
`},
		{"04", []string{"explain", "Loan"}, controller.ExitOK, `Loan (Kind)
  One book lent to one member until a due date.
  fields:
    due          string    required
  links:
    lentBook     exactly 1   a Loan is for a Book
    borrowedBy   exactly 1   a Loan is borrowed by a Member
`},
		{"04", []string{"explain", "Member", "Book"}, controller.ExitOK, `is a:   no: nothing makes a Member a Book
links:  Member  —hasLoan→  Loan  —lentBook→  Book
`},
		{"04", []string{"explain", "Book", "Member"}, controller.ExitOK, `is a:   no: nothing makes a Book a Member
links:  Book  ←lentBook—  Loan  —borrowedBy→  Member
`},
		{"05", []string{"explain", "ReferenceBook", "Book"}, controller.ExitOK, `is a:   yes: ReferenceBook extends Book
links:  ReferenceBook  ←lentBook—  Loan  —lentBook→  Book
`},
		{"05", []string{"explain", "PremiumMember", "Borrower"}, controller.ExitOK, `is a:   yes: PremiumMember extends Member, and Borrower lists Member
links:  PremiumMember  —hasLoan→  Loan  —borrowedBy→  Borrower
`},
		{"05", []string{"explain", "Book", "ReferenceBook"}, controller.ExitProblems, `is a:   no: nothing makes a Book a ReferenceBook
links:  no links connect Book to ReferenceBook
`},
		{"05", []string{"explain", "--tree"}, controller.ExitOK, `Book
└─ ReferenceBook
Member
└─ PremiumMember
PartnerLibrary
Loan
Borrower = Member | PartnerLibrary
`},
		{"05", []string{"explain", "Borrower"}, controller.ExitOK, `Borrower (Kind)
  Anyone who can take a loan.
  one of:  Member, PartnerLibrary
`},
		{"06", []string{"run", "examples/busy-week.of.yaml"}, controller.ExitOK, `derived:
  nothing
rejected:
  nothing
`},
		{"06", []string{"why", "loan/1"}, controller.ExitOK, `loan/1 is a Loan
  due: 2026-12-15
  loan/1 is for book/dune
  loan/1 is borrowed by member/ana
`},
		{"07", []string{"explain", "--rules"}, controller.ExitOK, `referenceBookIsNotLent        A reference book must not be lent, because it stays in the building.
memberHoldsAtMostThreeLoans   A member must not hold more than three loans at once, unless they are a premium member.
sequelsDoNotLoop              A book must not be a sequel of itself, directly or through other books.
Loan: lentBook                exactly 1
Loan: borrowedBy              exactly 1
`},
		{"07", []string{"run", "examples/atlas-lent.of.yaml"}, controller.ExitProblems, `derived:
  nothing
rejected:
  referenceBookIsNotLent: book/atlas is a reference book, so loan/2 must not lend it.
`},
		{"08", []string{"why", "member/ana"}, controller.ExitOK, `member/ana is a Member
  name: Ana
  member/ana has loan loan/1
  member/ana has borrowed book/dune      (derived)
`},
		{"08", []string{"why", "member/ana", "hasBorrowed", "book/dune"}, controller.ExitOK, `member/ana has borrowed book/dune
  by memberHasBorrowedBook, because:
    loan/1 is borrowed by member/ana
    loan/1 is for book/dune
`},
		{"08", []string{"why", "member/ana", "Member"}, controller.ExitOK, `member/ana is a Member
  written at examples/busy-week.of.yaml:13:1
`},
		{"08", []string{"why", "member/ana", "hasBorrowed", "book/atlas", "--facts", "examples/atlas-lent.of.yaml"}, controller.ExitOK, `member/ana has borrowed book/atlas
  by memberHasBorrowedBook, because:
    loan/2 is borrowed by member/ana
    loan/2 is for book/atlas
`},
		{"08", []string{"why", "member/ana", "hasBorrowed", "book/atlas", "--facts", "examples/busy-week.of.yaml"}, controller.ExitProblems, "does not hold: member/ana has borrowed book/atlas\n"},
		{"09", []string{"test"}, controller.ExitOK, `✓ lendingAReferenceBook    rejected by referenceBookIsNotLent, as expected
✓ onlyAnaHasBorrowedDune   matched as expected
2 passed, 0 failed
`},
		{"09", []string{"test", "--coverage"}, controller.ExitOK, `referenceBookIsNotLent        broken by 1 test, passed by none
memberHoldsAtMostThreeLoans   broken by none, passed by 1 test
sequelsDoNotLoop              no tests
memberHasBorrowedBook         matched by 1 test
`},
		{"10", []string{"pkg", "info"}, controller.ExitOK, `@acme/library 0.1.0
authors:              Ana Lima <ana@acme.example>
defines:              7 kinds, 2 value types, 4 links, 3 constraint rules, 1 derivative rule
exports kinds:        Book, ReferenceBook, Member, PremiumMember, Loan, Borrower
exports links:        lentBook, borrowedBy, hasBorrowed, sequelOf
exports value types:  Genre, Isbn
`},
		{"01", []string{"explain", "--tree"}, controller.ExitOK, "no kinds yet\n"},
		{"06", []string{"explain", "--rules"}, controller.ExitOK, "Loan: lentBook     exactly 1\nLoan: borrowedBy   exactly 1\n"},
	}
	for _, c := range cases {
		args := append([]string{"-C", findStepDir(c.step)}, c.args...)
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
		{findStepDir("02"), []string{"explain", "Shelf"}, "Shelf is not a Kind, a ValueType or an Action of the package or its dependencies"},
		{findStepDir("03"), []string{"explain", "Book", "--value", "x"}, "Book is not a ValueType of the package or its dependencies"},
		{findStepDir("08"), []string{"why", "book/atlas"}, "book/atlas is only in examples/atlas-lent.of.yaml, which the rules reject; use --facts examples/atlas-lent.of.yaml"},
		{findStepDir("08"), []string{"why", "book/emma"}, "book/emma is not a fact in the files of facts in examples/"},
		{findStepDir("08"), []string{"why", "member/ana", "hasBorrowed"}, "hasBorrowed is a link, so why needs the object too"},
		{findStepDir("08"), []string{"why", "member/ana", "Genre"}, "Genre is a ValueType; why takes a link or a kind"},
		{findStepDir("09"), []string{"ask", "whoHasBorrowedDune"}, "unexpected argument ask"},
		{findStepDir("02"), []string{"pkg", "info", "--tree"}, "unknown flag --tree"},
		{findStepDir("06"), []string{"check", "examples/busy-week.of.yaml"}, "check takes package folders; of-lang run examples/busy-week.of.yaml runs the rules over a file of facts"},
		{findStepDir("06"), []string{"run", "examples/busy-week.of.yaml", "."}, "unexpected argument ."},
		{findStepDir("02"), []string{"pkg"}, `expected one of "init", "info"`},
		{findStepDir("02"), []string{"package", "kinds"}, "unexpected argument kinds"},
		{findStepDir("02"), []string{"info"}, "unexpected argument info"},
		{findStepDir("02"), []string{"version"}, "unexpected argument version"},
		{findStepDir("05"), []string{"explain", "--rules", "Book"}, "explain --rules takes no name and no other flag"},
		{findStepDir("05"), []string{"explain", "--tree", "Book"}, "explain --tree takes no name"},
		{findStepDir("03"), []string{"explain", "--value", "1"}, "explain --value takes the name of one value type"},
		{findStepDir("06"), []string{"why", "loan/1", "--against", "x.yaml"}, "unknown flag --against"},
		{findStepDir("01"), []string{"pkg", "init", "-y"}, "is already a package: it has package.yaml"},
		{os.TempDir(), []string{"pkg", "info"}, "no package.yaml in . or a folder above it; of-lang pkg init makes one"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		var errOut bytes.Buffer
		code := operator.Run(t.Context(), append([]string{"-C", c.dir}, c.args...), strings.NewReader(""), &out, &errOut, "dev")
		if code != controller.ExitBroken || !strings.Contains(errOut.String(), c.want) {
			t.Errorf("of-lang %s: exit %d, error %q; want %q", strings.Join(c.args, " "), code, errOut.String(), c.want)
		}
	}
}

func TestRunWithACountProblem(t *testing.T) {
	dir := writeLibrary(t, [3]string{"examples/busy-week.of.yaml", "    lentBook: book/dune\n", ""},
		[3]string{"examples/busy-week.of.yaml", "use: [Book, Member, Loan, lentBook, borrowedBy]", "use: [Book, Member, Loan, borrowedBy]"})
	code, out := runTool(t, "-C", dir, "run", "examples/busy-week.of.yaml")
	want := "derived:\n  nothing\nrejected:\n  Loan.lentBook: loan/1 is for a Book: a Loan needs exactly 1, and loan/1 has 0\n"
	if code != controller.ExitProblems || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
	// From another folder, the file finds its package.
	code, out = runTool(t, "run", filepath.Join(dir, "examples", "busy-week.of.yaml"))
	if code != controller.ExitProblems || out != want {
		t.Errorf("from another folder: exit %d, output:\n%s", code, out)
	}
}

func TestRunWithABrokenFile(t *testing.T) {
	dir := writeLibrary(t, [3]string{"examples/busy-week.of.yaml", "kind: Member", "kind: Reader"})
	code, out := runTool(t, "-C", dir, "run", "examples/busy-week.of.yaml")
	if code != controller.ExitProblems || !strings.HasSuffix(out, "examples/busy-week.of.yaml:11:1: Reader is not defined in this file or imported (FL9)\n") {
		t.Errorf("exit %d, output:\n%s", code, out)
	}
}

func TestCommandsInASubfolder(t *testing.T) {
	code, out := runTool(t, "-C", filepath.Join(findStepDir("06"), "examples"), "why", "book/dune")
	want := `book/dune is a Book
  title: Dune
  isbn: 9780441013593
  pages: 412
  genre: fiction               (default)
  loan/1 is for book/dune
`
	if code != controller.ExitOK || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
}

func TestTestOutput(t *testing.T) {
	const tests = "tests/loans.of.yaml"
	dir := writeLibrary(t, [3]string{tests, "- $member: member/ana", "- $member: member/ben"},
		[3]string{tests, "      - { link: hasBorrowed, from: member/ana, to: book/dune }\n\nanaBorrowsNothing", "      - { link: hasBorrowed, from: member/ana, to: book/dune }\n      - { link: hasBorrowed, from: member/ana, to: book/emma }\n      - { link: hasBorrowed, from: loan/1, to: book/emma }\n\nanaBorrowsNothing"})
	code, out := runTool(t, "-C", dir, "test")
	want := `✗ anaBorrowsDune       expected derived, but not: member/ana has borrowed book/emma
                       expected derived, but not: loan/1 has borrowed book/emma
✓ anaBorrowsNothing    derived as expected
✗ whoHasBorrowedDune   expected a match with $member: member/ben, but there is none
                       matched unexpectedly: $member: member/ana
1 passed, 2 failed
`
	if code != controller.ExitProblems || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
}

func TestCoverage(t *testing.T) {
	const defs, tests = "defs/library.of.yaml", "tests/loans.of.yaml"
	dir := writeLibrary(t,
		[3]string{defs, "memberHasBorrowedBook:", `loanHasABook:
  is: Rule
  type: constraint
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
	want := `loanHasABook            broken by 1 test, passed by 2 tests
memberHasBorrowedBook   derived by 1 test, not derived by 1 test, matched by 1 test
`
	if code != controller.ExitOK || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
}

func TestInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "acme", "library")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := operator.Run(t.Context(), []string{"-C", dir, "pkg", "init"}, strings.NewReader("\n\nAna Lima <ana@acme.example>, Ben Okafor\n\n"), &out, &errOut, "dev")
	if errOut.Len() > 0 || code != controller.ExitOK {
		t.Fatalf("init: exit %d, %s, output:\n%s", code, errOut.String(), out.String())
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
	if code, out := runTool(t, "check", dir); code != controller.ExitOK || out != "ok\n" {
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
	code, out := runTool(t, "-C", dir, "pkg", "init", "-y")
	if code != controller.ExitOK || out != "made package.yaml, defs/, examples/ and tests/\n" {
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

func TestDescribeADependentPackage(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "library"), os.DirFS(findStepDir("10"))); err != nil {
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
		{[]string{"pkg", "info"}, "@acme/loans 0.1.0\nauthors:     Ben Okafor\ndefines:     1 kind, 2 links\nexports:     nothing\ndepends on:  @acme/library ^0.1, uses Book, Member\n"},
		{[]string{"explain", "Book"}, "Book (Kind)\n  A title the library holds. Copies of it may be lent.\n  examples:      Dune, The Hobbit\n  not examples:  a magazine issue, which the library never lends\n  fields:\n    title    string    required\n    pages    integer   required\n    series   string    optional\n    isbn     Isbn      required\n    genre    Genre     default fiction\n"},
	} {
		code, out := runTool(t, append([]string{"-C", loans}, c.args...)...)
		if code != controller.ExitOK || out != c.want {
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
		{"01", []string{"pkg", "info"}, "package"},
		{"05", []string{"explain", "--tree"}, "unions"},
		{"05", []string{"explain"}, "kinds"},
		{"04", []string{"explain", "Loan"}, "links"},
		{"03", []string{"explain", "Isbn"}, "allows"},
		{"03", []string{"explain", "Isbn", "--value", "1"}, "reasons"},
		{"04", []string{"explain", "Member", "Book"}, "paths"},
		{"05", []string{"explain", "ReferenceBook", "Book"}, "isA"},
		{"07", []string{"explain", "--rules"}, "rules"},
		{"07", []string{"run", "examples/atlas-lent.of.yaml"}, "rejected"},
		{"08", []string{"why", "member/ana"}, "facts"},
		{"08", []string{"why", "member/ana", "hasBorrowed", "book/dune"}, "because"},
		{"10", []string{"test", "--coverage"}, "rules"},
		{"10", []string{"pkg", "info"}, "exports"},
		{"10", []string{"pkg", "info"}, "dependsOn"},
	} {
		_, out := runTool(t, append([]string{"-C", findStepDir(c.step), "--format", "json"}, c.args...)...)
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

// package is the long form of pkg, and --version replaces the version
// command.
func TestPackageAliasAndVersion(t *testing.T) {
	_, short := runTool(t, "-C", findStepDir("10"), "pkg", "info")
	code, long := runTool(t, "-C", findStepDir("10"), "package", "info")
	if code != controller.ExitOK || long != short {
		t.Errorf("package info: exit %d, output:\n%s\nwant:\n%s", code, long, short)
	}
	code, out := runTool(t, "--version")
	if code != controller.ExitOK || !strings.HasPrefix(out, "of-lang ") {
		t.Errorf("--version: exit %d, output %q", code, out)
	}
}

// With --format json, the version is a JSON object, and an error is a JSON
// object on the error output, with the usage when the command line is wrong.
func TestJSONVersionAndErrors(t *testing.T) {
	code, out := runTool(t, "--format", "json", "--version")
	var version struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(out), &version); code != controller.ExitOK || err != nil || version.Version != "dev" {
		t.Errorf("--format json --version: exit %d, output %q", code, out)
	}
	for _, c := range []struct {
		args      []string
		want      string
		withUsage bool
	}{
		{[]string{"--format", "json", "check", "--nope"}, "unknown flag --nope", true},
		{[]string{"--format=json", "check", "/nope"}, "/nope has no package.yaml or package.yml", false},
	} {
		var out, errOut bytes.Buffer
		code := operator.Run(t.Context(), c.args, strings.NewReader(""), &out, &errOut, "dev")
		var body struct {
			Error string `json:"error"`
			Usage string `json:"usage"`
		}
		err := json.Unmarshal(errOut.Bytes(), &body)
		if code != controller.ExitBroken || err != nil || out.Len() > 0 || body.Error != c.want || (body.Usage != "") != c.withUsage {
			t.Errorf("of-lang %s: exit %d, output %q, error output %q; want %q", strings.Join(c.args, " "), code, out.String(), errOut.String(), c.want)
		}
	}
}
