// SPDX-License-Identifier: Apache-2.0

package test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openfjord/of-lang/cli/internal/controller"
	"github.com/openfjord/of-lang/cli/internal/operator"
)

const example = "../../examples/library"

func runTool(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := operator.Run(t.Context(), args, strings.NewReader(""), &out, &errOut, "dev")
	if errOut.Len() > 0 {
		t.Fatalf("of-lang %s: %s", strings.Join(args, " "), errOut.String())
	}
	return code, out.String()
}

func TestExamplePasses(t *testing.T) {
	t.Parallel()
	if code, out := runTool(t, "check", example); code != controller.ExitOK || out != "ok\n" {
		t.Errorf("check: exit %d, output:\n%s", code, out)
	}
	code, out := runTool(t, "test", example)
	if code != controller.ExitOK || !strings.HasSuffix(out, " passed, 0 failed\n") {
		t.Errorf("test: exit %d, output:\n%s", code, out)
	}
}

// copyExample copies the example package to a temporary folder, next to the
// packages it depends on, and applies one replacement to one of its files.
func copyExample(t *testing.T, file, old, replacement string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Dir(example))); err != nil {
		t.Fatalf("copy examples: %v", err)
	}
	dir := filepath.Join(root, filepath.Base(example))
	path := filepath.Join(dir, file)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	if !bytes.Contains(data, []byte(old)) {
		t.Fatalf("%s does not contain %q", file, old)
	}
	if err := os.WriteFile(path, bytes.Replace(data, []byte(old), []byte(replacement), 1), 0o600); err != nil {
		t.Fatalf("write %s: %v", file, err)
	}
	return dir
}

func TestBrokenPackages(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, file, old, replacement, command, want string
	}{
		{
			name: "reads without to", file: "defs/library.of.yaml",
			old: `reads: "{from} is for {to}"`, replacement: `reads: "{from} is for a book"`,
			command: "check", want: "library.of.yaml:45:3: the reads of lentBook must use both {from} and {to} (LK2)",
		},
		{
			name: "derived fact that does not hold", file: "tests/lending-a-reference-book.of.yaml",
			old: "  expect:\n", replacement: "  expect:\n    derived:\n      - { link: lentBook, from: loan/2, to: book/dune }\n",
			command: "test", want: "expected derived, but not: loan/2 is for book/dune",
		},
		{
			name: "pattern that finds another row", file: "tests/only-ana-has-borrowed-dune.of.yaml",
			old: "- $member: member/ana", replacement: "- $member: member/ben",
			command: "test", want: "expected a match with $member: member/ben, but there is none",
		},
		{
			name: "term that does not hold", file: "tests/lending-a-reference-book.of.yaml",
			old: "  expect:\n", replacement: "  expect:\n    derived:\n      - kind: ReferenceBook\n        is a: Member\n",
			command: "test", want: "expected derived, but not: ReferenceBook is a Member",
		},
		{
			name: "names that differ only by case", file: "defs/library.of.yaml",
			old: "memberHasBorrowedBook:\n", replacement: "hasborrowed:\n",
			command: "check", want: "hasBorrowed differs from hasborrowed, defined at",
		},
		{
			name: "doc that does not exist", file: "defs/library.of.yaml",
			old: "Member:\n", replacement: "LendingRules:\n  is: Doc\n  path: file:../docs/nope.md\n\nMember:\n",
			command: "check", want: "../docs/nope.md does not exist (DC3)",
		},
		{
			name: "kind that lists a kind as a doc", file: "defs/library.of.yaml",
			old: "  notExamples:\n", replacement: "  docs: [Member]\n  notExamples:\n",
			command: "check", want: "Member is a Kind, not a Doc (KD14)",
		},
		{
			name: "isbn that does not match its pattern", file: "tests/lending-a-reference-book.of.yaml",
			old: `isbn: "9780000000001"`, replacement: `isbn: "978"`,
			command: "test", want: "(FC4)",
		},
		{
			name: "fact of an unknown kind", file: "tests/lending-a-reference-book.of.yaml",
			old: "kind: ReferenceBook\n", replacement: "kind: Atlas\n",
			command: "test", want: "lending-a-reference-book.of.yaml:9:7: Atlas is not defined in this file or imported (FL9)\n",
		},
		{
			name: "import that a file of facts does not use", file: "examples/busy-week.of.yaml",
			old: "borrowedBy]\n", replacement: "borrowedBy, sequelOf]\n",
			command: "check", want: "busy-week.of.yaml:3:53: sequelOf is imported and not used (FL20)",
		},
		{
			name: "import that a test file does not use", file: "tests/lending-a-reference-book.of.yaml",
			old: "referenceBookIsNotLent]", replacement: "referenceBookIsNotLent, sequelsDoNotLoop]",
			command: "test", want: "sequelsDoNotLoop is imported and not used (FL20)",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := copyExample(t, c.file, c.old, c.replacement)
			code, out := runTool(t, c.command, dir)
			if code != controller.ExitProblems || !strings.Contains(out, c.want) {
				t.Errorf("%s: exit %d, want %q in output:\n%s", c.command, code, c.want, out)
			}
		})
	}
}

// A condition on a part of a oneOf field allows the value of each choice, and
// rejects a value that no choice allows.
func TestPartOfEachChoice(t *testing.T) {
	t.Parallel()
	const variants = "../../docs/by-example/variants"
	const pattern = "tests/matches/only-the-database-has-fixed-replicas.of.yaml"
	copyOf := func(old, replacement string) string {
		root := t.TempDir()
		if err := os.CopyFS(root, os.DirFS(variants)); err != nil {
			t.Fatalf("copy variants: %v", err)
		}
		path := filepath.Join(root, pattern)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", pattern, err)
		}
		if !bytes.Contains(data, []byte(old)) {
			t.Fatalf("%s does not contain %q", pattern, old)
		}
		if err := os.WriteFile(path, bytes.ReplaceAll(data, []byte(old), []byte(replacement)), 0o600); err != nil {
			t.Fatalf("write %s: %v", pattern, err)
		}
		return root
	}
	second := copyOf("value: fixed", "value: automatic")
	if code, out := runTool(t, "check", second); code != controller.ExitOK {
		t.Errorf("the value of the second choice: exit %d, output:\n%s", code, out)
	}
	none := copyOf("value: fixed", "value: manual")
	if code, out := runTool(t, "test", none); code != controller.ExitProblems || !strings.Contains(out, "(TS8)") {
		t.Errorf("a value of no choice: exit %d, want TS8 in output:\n%s", code, out)
	}
}
