// SPDX-License-Identifier: Apache-2.0

package test

import (
	"flag"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openfjord/of-lang/cli/internal/controller"
)

// showRules logs the output of each case that breaks a rule, to help write
// the message that the case expects.
var showRules = flag.Bool("rules.show", false, "log the output of each rule case that breaks a rule")

// ruleCase is one test of a numbered rule of the reference, run on the
// library package with some changes. A case that breaks the rule expects the
// exit code for problems and a message in the output; a case that keeps the
// rule expects the package to pass.
type ruleCase struct {
	rule, name string
	// command is the command and its arguments; an argument with a / is a
	// path in the package.
	command string
	// want is the message that the output must contain; "" when the case
	// keeps the rule.
	want string
	// code is the rule that the message must name, in parentheses; "" for
	// a message that names no rule, such as the message of a constraint.
	code    string
	changes [][3]string
}

// breaks is a case where the changed package breaks the rule and the tool
// says so with the message want.
func breaks(rule, name, command, want string, changes ...[3]string) ruleCase {
	return ruleCase{rule: rule, name: name, command: command, want: want, code: rule, changes: changes}
}

// breaksAs is a case that breaks the rule, where the tool names a more
// precise rule in the message: code.
func breaksAs(rule, code, name, command, want string, changes ...[3]string) ruleCase {
	return ruleCase{rule: rule, name: name, command: command, want: want, code: code, changes: changes}
}

// rejects is a case that breaks a rule which the tool checks when it runs
// the rules over facts: the message is a violation, and names no rule.
func rejects(rule, name, command, want string, changes ...[3]string) ruleCase {
	return ruleCase{rule: rule, name: name, command: command, want: want, changes: changes}
}

// keeps is a case where the changed package uses what the rule is about,
// keeps the rule, and passes.
func keeps(rule, name, command string, changes ...[3]string) ruleCase {
	return ruleCase{rule: rule, name: name, command: command, changes: changes}
}

// The files of the library package.
const (
	libManifest = "package.yaml"
	libDefs     = "defs/library.of.yaml"
	libFacts    = "examples/busy-week.of.yaml"
	libTests    = "tests/loans.of.yaml"
)

// addDef adds statements to the definitions of the library, before the
// derivative.
func addDef(text string) [3]string {
	return [3]string{libDefs, "memberHasBorrowedBook:", text + "\nmemberHasBorrowedBook:"}
}

// replace changes one text in one file of the library.
func replace(file, old, replacement string) [3]string {
	return [3]string{file, old, replacement}
}

// newFile adds a file to the library, or replaces a whole file.
func newFile(file, text string) [3]string {
	return [3]string{file, "", text}
}

// allRuleCases holds the cases of each page of the reference.
func allRuleCases() []ruleCase {
	var all []ruleCase
	for _, cs := range [][]ruleCase{
		filesRuleCases, packageRuleCases, kindRuleCases, linkRuleCases,
		factRuleCases, constraintRuleCases, derivativeRuleCases,
		testRuleCases, pendingRuleCases, tagRuleCases,
		actionRuleCases, idRuleCases,
	} {
		all = append(all, cs...)
	}
	return all
}

func TestRules(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, c := range allRuleCases() {
		name := c.rule + "/" + c.name
		if seen[name] {
			t.Fatalf("two cases are named %s", name)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := writeLibrary(t, c.changes...)
			args := strings.Fields(c.command)
			for i, a := range args[1:] {
				if strings.Contains(a, "/") {
					args[i+1] = filepath.Join(dir, a)
				}
			}
			// A command with no path runs on the package; run takes the
			// file of facts alone.
			if len(args) == 1 {
				args = append(args[:1], append([]string{dir}, args[1:]...)...)
			}
			code, out := runTool(t, args...)
			if c.want == "" {
				if code != controller.ExitOK || strings.Contains(out, "("+c.rule+")") {
					t.Errorf("%s: exit %d, want %d and nothing about %s in the output:\n%s", c.command, code, controller.ExitOK, c.rule, out)
				}
				return
			}
			if *showRules {
				t.Logf("output:\n%s", out)
			}
			if code != controller.ExitProblems || !strings.Contains(out, c.want) {
				t.Errorf("%s: exit %d, want %d and %q in the output:\n%s", c.command, code, controller.ExitProblems, c.want, out)
			}
			if c.code != "" && !strings.Contains(out, "("+c.code+")") {
				t.Errorf("%s: the output does not name (%s):\n%s", c.command, c.code, out)
			}
		})
	}
}
