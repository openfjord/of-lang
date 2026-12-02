// SPDX-License-Identifier: Apache-2.0

package operator

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openfjord/of-lang/cli/internal/controller"
)

const countsExample = "../../../docs/by-example/link-counts"

// copyCounts copies the link-counts package to a temporary folder and
// applies one replacement to one of its files.
func copyCounts(t *testing.T, file, old, replacement string) string {
	t.Helper()
	return copyPackage(t, countsExample, file, old, replacement)
}

// copyPackage copies a package to a temporary folder and applies one
// replacement to one of its files.
func copyPackage(t *testing.T, src, file, old, replacement string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatalf("copy package: %v", err)
	}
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

func TestLinkCounts(t *testing.T) {
	t.Parallel()
	const defs = "defs/service.of.yaml"
	const facts = "tests/examples/service-without-team.of.yaml"
	const example = "examples/service-without-team.of.yaml"
	narrower := func(count string) string {
		return "PublicService:\n  is: Kind\n  extends: Service\n  definition: A service that customers call.\n  links:\n    ownedBy: " + count + "\n\nownedBy:\n  is: Link\n"
	}
	cases := []struct {
		name, file, old, replacement, command, arg string
		wantCode                                   int
		want                                       string
	}{
		{
			name: "package as written", file: defs,
			old: "ownedBy: exactly 1", replacement: "ownedBy: exactly 1",
			command: "test", wantCode: controller.ExitOK, want: "1 passed, 0 failed",
		},
		{
			name: "count that is not a count", file: defs,
			old: "ownedBy: exactly 1", replacement: "ownedBy: one",
			command: "check", wantCode: controller.ExitProblems, want: `the count of ownedBy is "one"; a count is exactly N, at least N, at most N or none, where N is 1 or more (KD16)`,
		},
		{
			name: "count of zero", file: defs,
			old: "ownedBy: exactly 1", replacement: "ownedBy: at most 0",
			command: "check", wantCode: controller.ExitProblems, want: "(KD16)",
		},
		{
			name: "link that starts at a different kind", file: defs,
			old: "ownsService: at least 1", replacement: "ownedBy: at least 1",
			command: "check", wantCode: controller.ExitProblems, want: "Team counts ownedBy, which starts at Service, and Team is not a Service (KD15)",
		},
		{
			name: "name that is not a link", file: defs,
			old: "ownsService: at least 1", replacement: "Service: at least 1",
			command: "check", wantCode: controller.ExitProblems, want: "Service is a Kind, not a Link (KD15)",
		},
		{
			name: "narrower kind makes the count wider", file: defs,
			old: "ownedBy:\n  is: Link\n", replacement: narrower("at most 2"),
			command: "check", wantCode: controller.ExitProblems, want: "PublicService has at most 2 of ownedBy, but Service has exactly 1; a narrower kind only makes a count stricter (KD18)",
		},
		{
			name: "narrower kind keeps the count", file: defs,
			old: "ownedBy:\n  is: Link\n", replacement: narrower("exactly 1"),
			command: "check", wantCode: controller.ExitOK, want: "ok",
		},
		{
			name: "union states a count", file: defs,
			old:         "ownedBy:\n  is: Link\n",
			replacement: "Owned:\n  is: Kind\n  definition: A thing that a team owns.\n  oneOf: [Service, Team]\n  links:\n    ownedBy: at most 1\n\nownedBy:\n  is: Link\n",
			command:     "check", wantCode: controller.ExitProblems, want: "Owned counts ownedBy, which starts at Service, and Team is not a Service (KD15)",
		},
		{
			name: "two teams own one service", file: example,
			old: "    ownedBy: team/web\n", replacement: "    ownedBy: [team/web, team/data]\n",
			command: "run", arg: example, wantCode: controller.ExitProblems, want: "Service.ownedBy: service/checkout is owned by a Team: a Service needs exactly 1, and service/checkout has 2",
		},
		{
			name: "count that the test does not expect", file: facts,
			old: "      - { kind: Service, link: ownedBy }\n", replacement: "",
			command: "test", wantCode: controller.ExitProblems, want: "rejected unexpectedly by Service.ownedBy: service/search is owned by a Team: a Service needs exactly 1, and service/search has 0",
		},
		{
			name: "expected count that nothing breaks", file: facts,
			old: "    - name: team/data\n      kind: Team\n      fields:\n        name: data\n", replacement: "",
			command: "test", wantCode: controller.ExitProblems, want: "expected rejection by Team.ownsService, but nothing broke it",
		},
		{
			name: "kind that states no such count", file: facts,
			old: "{ kind: Team, link: ownsService }", replacement: "{ kind: Team, link: ownedBy }",
			command: "test", wantCode: controller.ExitProblems, want: "Team states no count for ownedBy (TS18)",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := copyCounts(t, c.file, c.old, c.replacement)
			args := []string{c.command, dir}
			if c.arg != "" {
				args = []string{c.command, filepath.Join(dir, c.arg)}
			}
			code, out := runTool(t, args...)
			if code != c.wantCode || !strings.Contains(out, c.want) {
				t.Errorf("%s: exit %d, want %d and %q in output:\n%s", c.command, code, c.wantCode, c.want, out)
			}
		})
	}
}
