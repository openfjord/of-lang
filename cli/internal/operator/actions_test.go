// SPDX-License-Identifier: Apache-2.0

package operator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openfjord/of-lang/cli/internal/controller"
)

const (
	actionsExample = "../../../docs/by-example/actions"
	idsExample     = "../../../docs/by-example/ids"
)

// edit is one replacement in one file of a package.
type edit struct{ file, old, replacement string }

// change is one replacement in one file of a package, more replacements if
// the case needs them, the command to run on the result, and what it must
// print.
type change struct {
	name, file, old, replacement, command, arg string
	more                                       []edit
	wantCode                                   int
	want                                       string
}

func runChanges(t *testing.T, src string, cases []change) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := copyPackage(t, src, c.file, c.old, c.replacement)
			for _, e := range c.more {
				replaceIn(t, filepath.Join(dir, e.file), e.old, e.replacement)
			}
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

// replaceIn replaces old with replacement in one file, once.
func replaceIn(t *testing.T, path, old, replacement string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s does not have %q", path, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), old, replacement, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestActions(t *testing.T) {
	t.Parallel()
	const people = "defs/people.of.yaml"
	const service = "defs/service.of.yaml"
	const terms = "tests/terms/identities.of.yaml"
	runChanges(t, actionsExample, []change{
		{
			name: "package as written", file: service, old: "by: [Engineer]", replacement: "by: [Engineer]",
			command: "test", wantCode: controller.ExitOK, want: "1 passed, 0 failed",
		},
		{
			name: "kind named Identity", file: people, old: "Operator:\n", replacement: "IDENTITY:\n  is: Kind\n  definition: A kind with a name that the language keeps.\n\nOperator:\n",
			command: "check", wantCode: controller.ExitProblems, want: "IDENTITY is the name of a kind that the language gives; choose a different name (ID1)",
		},
		{
			name: "action by a kind that is not an identity",
			more: []edit{{file: service, old: "use: [Engineer, Operator]", replacement: "use: [Operator]"}},
			file: service, old: "by: [Engineer]", replacement: "by: [Service]",
			command: "check", wantCode: controller.ExitProblems, want: "Service is not an identity, so it cannot do createService; a kind is an identity when it extends Identity (AC5)",
		},
		{
			name: "kind that stops being an identity", file: people, old: "  extends: Identity\n  definition: A program", replacement: "  definition: A program",
			command: "check", wantCode: controller.ExitProblems, want: "Operator is a union with a kind that is not an identity, so it cannot do retireService; each listed kind must extend Identity (AC5)",
		},
		{
			name: "action by Identity itself",
			more: []edit{{file: service, old: "use: [Engineer, Operator]", replacement: "use: [Operator]"}},
			file: service, old: "by: [Engineer]", replacement: "by: [Identity]",
			command: "check", wantCode: controller.ExitProblems, want: "createService names Identity under by; name the identity kinds that can do it (AC5)",
		},
		{
			name: "identity named two times", file: service, old: "by: [Engineer]", replacement: "by: [Engineer, Engineer]",
			command: "check", wantCode: controller.ExitProblems, want: "createService names Engineer two times under by (AC5)",
		},
		{
			name: "action with no by",
			more: []edit{{file: service, old: "use: [Engineer, Operator]", replacement: "use: [Operator]"}},
			file: service, old: "  by: [Engineer]\n", replacement: "",
			command: "check", wantCode: controller.ExitProblems, want: "action createService needs by, with one identity kind or more: an action that no identity can do is an error (AC4)",
		},
		{
			name: "action with an empty by",
			more: []edit{{file: service, old: "use: [Engineer, Operator]", replacement: "use: [Operator]"}},
			file: service, old: "by: [Engineer]", replacement: "by: []",
			command: "check", wantCode: controller.ExitProblems, want: "(AC4)",
		},
		{
			name: "action with no definition", file: service, old: "  definition: Adds a service with its name.\n", replacement: "",
			command: "check", wantCode: controller.ExitProblems, want: "(AC1)",
		},
		{
			name: "action with no actsOn", file: service, old: "  actsOn: Service\n  takes: [name]\n", replacement: "",
			command: "check", wantCode: controller.ExitProblems, want: "action createService needs actsOn: the kind that it works on (AC2)",
		},
		{
			name: "action on a link", file: service, old: "actsOn: Service\n  takes: [name]", replacement: "actsOn: Engineer\n  takes: [name]",
			command: "check", wantCode: controller.ExitOK, want: "ok",
		},
		{
			name: "takes a name that the kind does not have", file: service, old: "takes: [name]", replacement: "takes: [colour]",
			command: "check", wantCode: controller.ExitProblems, want: "createService takes colour, which is not a field or a link of Service (AC3)",
		},
		{
			name: "takes a name two times", file: service, old: "takes: [name]", replacement: "takes: [name, name]",
			command: "check", wantCode: controller.ExitProblems, want: "createService takes name two times (AC3)",
		},
		{
			name: "action name of one word", file: service, old: "createService:\n", replacement: "create:\n",
			command: "check", wantCode: controller.ExitProblems, want: "action create needs two or more words in lowerCamelCase, such as retireService (AC7)",
		},
		{
			name: "action with an unknown key", file: service, old: "takes: [name]", replacement: "takes: [name]\n  when: always",
			command: "check", wantCode: controller.ExitProblems, want: "when is not allowed here",
		},
		{
			name: "exported action", file: "package.yaml", old: "rdfNamespace: actions\n", replacement: "rdfNamespace: actions\nexports:\n  kinds: [createService]\n",
			command: "check", wantCode: controller.ExitProblems, want: "exports createService, an action; an action is internal to its package (AC8)",
		},
		{
			name: "action with docs that name a kind", file: service, old: "  by: [Engineer]\n", replacement: "  by: [Engineer]\n  docs: [Service]\n",
			command: "check", wantCode: controller.ExitProblems, want: "(AC9)",
		},
		{
			name: "union that lists Identity", file: people, old: "oneOf: [Engineer, DeployAgent]", replacement: "oneOf: [DeployAgent, Identity]",
			command: "check", wantCode: controller.ExitProblems, want: "Operator lists Identity; a union lists identity kinds, never Identity itself (ID4)",
		},
		{
			name: "term that an identity is an engineer", file: terms, old: "    notDerived:\n      - kind: Identity\n        is a: Engineer\n", replacement: "      - kind: Identity\n        is a: Engineer\n",
			command: "test", wantCode: controller.ExitProblems, want: "✗",
		},
	})
}

func TestIdentityFacts(t *testing.T) {
	t.Parallel()
	const people = "defs/people.of.yaml"
	runChanges(t, actionsExample, []change{
		{
			name: "fact that names Identity", file: "tests/terms/identities.of.yaml",
			old: "  expect:\n", replacement: "  facts:\n    - name: ana\n      kind: Identity\n  expect:\n",
			command: "test", wantCode: controller.ExitProblems, want: "fact ana names Identity; a fact names a kind that extends it (ID3)",
		},
		{
			name: "derivative that becomes Identity", file: people,
			old: "Operator:\n", replacement: "makeIdentity:\n  is: Rule\n  type: derivative\n  says: An engineer becomes an identity.\n  match:\n    - kind: { name: Engineer, as: $who }\n  derive:\n    - node: $who\n      becomes: Identity\n\nOperator:\n",
			command: "check", wantCode: controller.ExitProblems, want: "becomes names Identity; a derivative names a kind that extends it (ID3)",
		},
		{
			name: "rule over every identity", file: people,
			old: "Operator:\n", replacement: "noRoot:\n  is: Rule\n  type: constraint\n  says: No identity has the id root.\n  match:\n    - kind: { name: Identity, as: $who }\n  filter:\n    - node: $who\n      equals: { value: root }\n  message: \"{$who} is kept.\"\n\nOperator:\n",
			command: "check", wantCode: controller.ExitOK, want: "ok",
		},
	})
}

func TestIDForms(t *testing.T) {
	t.Parallel()
	const defs = "defs/service.of.yaml"
	const facts = "tests/examples/short-id.of.yaml"
	const example = "examples/short-id.of.yaml"
	runChanges(t, idsExample, []change{
		{
			name: "package as written", file: defs, old: `id: "team/{name}"`, replacement: `id: "team/{name}"`,
			command: "test", wantCode: controller.ExitOK, want: "1 passed, 0 failed",
		},
		{
			name: "part that names nothing", file: defs, old: `id: "team/{name}"`, replacement: `id: "team/{title}"`,
			command: "check", wantCode: controller.ExitProblems, want: "the id of Team names title, which is not a field of Team and not a link that it counts as exactly 1 (KD20)",
		},
		{
			name: "id with no part", file: defs, old: `id: "team/{name}"`, replacement: `id: "team"`,
			command: "check", wantCode: controller.ExitProblems, want: `id "team" has no part in braces; an id names one field or link or more (KD20)`,
		},
		{
			name: "brace with no end", file: defs, old: `id: "team/{name}"`, replacement: `id: "team/{name"`,
			command: "check", wantCode: controller.ExitProblems, want: `id "team/{name" has a { with no } after it (KD20)`,
		},
		{
			name: "optional field part", file: defs, old: "    name:\n      type: string\n  links:", replacement: "    name:\n      type: string\n      optional: true\n  links:",
			command: "check", wantCode: controller.ExitProblems, want: "the id of Service names name, which is optional and has no default; each part of an id needs a value (KD21)",
		},
		{
			name: "field part with a default", file: defs, old: "    name:\n      type: string\n  links:", replacement: "    name:\n      type: string\n      default: main\n  links:",
			command: "check", wantCode: controller.ExitOK, want: "ok",
		},
		{
			name: "field part that is not text or a number", file: defs, old: "    name:\n      type: string\n  links:", replacement: "    name:\n      type: boolean\n  links:",
			command: "check", wantCode: controller.ExitProblems, want: "the id of Service names name, which is not text or a whole number (KD21)",
		},
		{
			name: "link part with no count of exactly 1", file: defs, old: "ownedBy: exactly 1", replacement: "ownedBy: at most 1",
			command: "check", wantCode: controller.ExitProblems, want: "the id of Service names ownedBy, which Service does not count as exactly 1; a link part needs one thing at the other end (KD21)",
		},
		{
			name: "union with an id", file: defs, old: "ownedBy:\n  is: Link\n", replacement: "Owned:\n  is: Kind\n  definition: A team or a service.\n  oneOf: [Team, Service]\n  id: \"x/{name}\"\n\nownedBy:\n  is: Link\n",
			command: "check", wantCode: controller.ExitProblems, want: "Owned is a union, so it has no id; its listed kinds keep their own (KD22)",
		},
		{
			name: "narrower kind with its own id", file: facts, old: "name: service/checkout", replacement: "name: team/web/service/checkout",
			more:    []edit{{file: facts, old: "  expect:\n    rejected:\n      - { kind: Service, id: true }\n", replacement: "  expect: {}\n"}},
			command: "test", wantCode: controller.ExitOK, want: "1 passed, 0 failed",
		},
		{
			name: "narrower kind without its own id", file: facts, old: "name: service/checkout", replacement: "name: team/web/service/checkout",
			more: []edit{
				{file: facts, old: "  expect:\n    rejected:\n      - { kind: Service, id: true }\n", replacement: "  expect: {}\n"},
				{file: defs, old: "  id: \"public/{name}\"\n", replacement: ""},
			},
			command: "test", wantCode: controller.ExitProblems, want: "rejected unexpectedly by Service.id: the id of public/store must be team/web/service/store",
		},
		{
			name: "wrong id that the test does not expect", file: facts, old: "  expect:\n    rejected:\n      - { kind: Service, id: true }\n", replacement: "  expect: {}\n",
			command: "test", wantCode: controller.ExitProblems, want: "rejected unexpectedly by Service.id: the id of service/checkout must be team/web/service/checkout",
		},
		{
			name: "wrong id on a kind with no form", file: facts, old: "{ kind: Service, id: true }", replacement: "{ kind: Service, id: true }\n      - { kind: Team, id: true }",
			command: "test", wantCode: controller.ExitProblems, want: "expected rejection by Team.id, but nothing broke it",
		},
		{
			name: "wrong id with another key", file: facts, old: "{ kind: Service, id: true }", replacement: "{ kind: Service, id: true, link: ownedBy }",
			command: "test", wantCode: controller.ExitProblems, want: "a wrong id under rejected has kind and id: true (TS22)",
		},
		{
			name: "run tells the id that the form gives", file: example, old: "service/checkout:", replacement: "service/checkout:",
			command: "run", arg: example, wantCode: controller.ExitProblems, want: `Service.id: the id of service/checkout must be team/web/service/checkout, from the form "{ownedBy}/service/{name}" of Service`,
		},
		{
			name: "run accepts the right id", file: example, old: "service/checkout:", replacement: "team/web/service/checkout:",
			command: "run", arg: example, wantCode: controller.ExitOK, want: "rejected:\n  nothing",
		},
	})
}

// The tests run one at a time, because -C changes the folder of the process.
func TestExplainActionsAndIDs(t *testing.T) {
	cases := []struct {
		name, src, old, replacement string
		args                        []string
		want                        []string
	}{
		{
			name: "action", src: actionsExample, args: []string{"explain", "retireService"},
			want: []string{"retireService (Action)", "acts on:  Service", "takes:    status", "by:       Operator"},
		},
		{
			name: "action as JSON", src: actionsExample, args: []string{"--format", "json", "explain", "retireService"},
			want: []string{`"sort": "Action"`, `"actsOn": "Service"`, `"by": [`},
		},
		{
			name: "identity kind", src: actionsExample, args: []string{"explain", "Engineer"},
			want: []string{"extends:   Identity", "identity:  yes: its things can do actions"},
		},
		{
			name: "identity kind as JSON", src: actionsExample, args: []string{"--format", "json", "explain", "Engineer"},
			want: []string{`"identity": true`},
		},
		{
			name: "package info counts actions", src: actionsExample, args: []string{"pkg", "info"},
			want: []string{"defines:  4 kinds, 2 actions"},
		},
		{
			name: "id of a kind", src: idsExample, args: []string{"explain", "Service"},
			want: []string{"id:  {ownedBy}/service/{name}"},
		},
		{
			name: "id that a narrower kind gets", src: idsExample, old: "  id: \"public/{name}\"\n", replacement: "",
			args: []string{"explain", "PublicService"},
			want: []string{"id:       {ownedBy}/service/{name} (from Service)"},
		},
		{
			name: "ids among the rules", src: idsExample, args: []string{"explain", "--rules"},
			want: []string{"Team: id ", "PublicService: id   public/{name}"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := copyPackage(t, c.src, "defs/service.of.yaml", c.old, c.replacement)
			code, out := runTool(t, append([]string{"-C", dir}, c.args...)...)
			if code != controller.ExitOK {
				t.Fatalf("exit %d, want %d:\n%s", code, controller.ExitOK, out)
			}
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("want %q in output:\n%s", w, out)
				}
			}
		})
	}
}
