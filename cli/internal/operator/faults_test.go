// SPDX-License-Identifier: Apache-2.0

package operator

import (
	"regexp"
	"strings"
	"testing"

	"github.com/openfjord/of-lang/cli/internal/controller"
)

// A problem that points at a second place writes it as file:line:column,
// with nothing after it: no stray ": " before the rest of the message.
// It uses -C, which changes the folder of the process, so it does not run in
// parallel.
func TestProblemThatPointsAtASecondPlace(t *testing.T) {
	cases := []struct {
		name   string
		change [3]string
		want   string
	}{
		{
			name:   "names that differ only by case",
			change: [3]string{"defs/library.of.yaml", "Loan:\n", "LentBook:\n  is: Kind\n  definition: A book that is out.\n\nLoan:\n"},
			want:   `^defs/library\.of\.yaml:\d+:1: (LentBook differs from lentBook|lentBook differs from LentBook), defined at \S+library\.of\.yaml:\d+:1, only by case \(FL6\)\n$`,
		},
		{
			name:   "name defined twice",
			change: [3]string{"defs/more.of.yaml", "", "Member:\n  is: Kind\n  definition: A reader.\n"},
			want:   `^defs/\S+\.of\.yaml:\d+:1: Member is already defined at \S+\.of\.yaml:\d+:1 \(FL6\)\n$`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := writeLibrary(t, c.change)
			code, out := runTool(t, "-C", dir, "check")
			if code != controller.ExitProblems || !regexp.MustCompile(c.want).MatchString(out) {
				t.Errorf("exit %d, output:\n%s\nwant it to match %s", code, out, c.want)
			}
		})
	}
}

// is set and is not set take only true: any other value is a problem, so
// that is set: false does not stand for is set.
func TestIsSetTakesOnlyTrue(t *testing.T) {
	t.Parallel()
	rule := func(word, value string) [3]string {
		return [3]string{"defs/library.of.yaml", "memberHasBorrowedBook:\n", `bookHasATitle:
  is: Rule
  type: constraint
  says: A book must have a title.
  match:
    - kind: { name: Book, as: $book }
  filter:
    - node: $book
      field: title
      ` + word + `: ` + value + `
  message: "{$book} has no title."

memberHasBorrowedBook:
`}
	}
	for _, word := range []string{"is set", "is not set"} {
		if code, out := runTool(t, "check", writeLibrary(t, rule(word, "true"))); code != controller.ExitOK {
			t.Errorf("%s: true: exit %d, output:\n%s", word, code, out)
		}
		for _, value := range []string{"false", "yes", "[true]"} {
			code, out := runTool(t, "check", writeLibrary(t, rule(word, value)))
			want := word + " takes only true, as in " + word + ": true (CN7)"
			if code != controller.ExitProblems || !strings.Contains(out, want) {
				t.Errorf("%s: %s: exit %d, want %q in output:\n%s", word, value, code, want, out)
			}
		}
	}
}

// An import that a file of facts does not use is a problem, and the rules
// still run over the file: run shows what they derive and reject, and
// check lists the problem next to the others.
func TestUnusedImportDoesNotStopTheRun(t *testing.T) {
	unused := [3]string{"examples/busy-week.of.yaml", "borrowedBy]", "borrowedBy, hasBorrowed]"}
	const problem = "examples/busy-week.of.yaml:3:53: hasBorrowed is imported and not used (FL20)"

	dir := writeLibrary(t, unused)
	code, out := runTool(t, "-C", dir, "run", "examples/busy-week.of.yaml")
	want := "derived:\n" +
		"  member/ana has borrowed book/dune  (derivative memberHasBorrowedBook)\n" +
		"rejected:\n" +
		"  nothing\n" +
		"problems:\n" +
		"  " + problem + "\n"
	if code != controller.ExitProblems || out != want {
		t.Errorf("run: exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}

	dir = writeLibrary(t, unused, [3]string{"examples/busy-week.of.yaml", "    lentBook: book/dune\n", ""})
	code, out = runTool(t, "-C", dir, "run", "examples/busy-week.of.yaml")
	// Without its link, lentBook is not used either.
	want = "derived:\n" +
		"  nothing\n" +
		"rejected:\n" +
		"  Loan.lentBook: loan/1 is for a Book: a Loan needs exactly 1, and loan/1 has 0\n" +
		"problems:\n" +
		"  examples/busy-week.of.yaml:3:31: lentBook is imported and not used (FL20)\n" +
		"  " + problem + "\n"
	if code != controller.ExitProblems || out != want {
		t.Errorf("run without a link: exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}

	// run --against shows no problems next to the changes, so it stops at one.
	dir = writeLibrary(t, unused)
	code, out = runTool(t, "-C", dir, "run", "examples/busy-week.of.yaml", "--against", "examples/busy-week.of.yaml")
	if code != controller.ExitProblems || out != problem+"\n" {
		t.Errorf("run --against: exit %d, output:\n%s", code, out)
	}
}
