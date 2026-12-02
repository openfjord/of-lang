// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// question is one thing that init asks, with the answer that Enter gives.
type question struct {
	prompt string
	answer string
}

var notName = regexp.MustCompile(`[^a-z0-9-]+`)

// nameFrom makes a package name, or one part of it, from a folder name:
// lowercase letters, digits and hyphens, with a letter first.
func nameFrom(folder string) string {
	s := notName.ReplaceAllString(strings.ToLower(folder), "-")
	s = strings.TrimLeft(s, "-0123456789")
	return strings.TrimRight(s, "-")
}

// defaultAuthor is the author that git knows, or else the user's login.
func defaultAuthor() string {
	ask := func(key string) string {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "git", "config", "--get", key).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	name, email := ask("user.name"), ask("user.email")
	switch {
	case name != "" && email != "":
		return name + " <" + email + ">"
	case name != "":
		return name
	default:
		return os.Getenv("USER")
	}
}

// initPackage makes a package in the current folder: it asks for the name, the
// version, the authors and the RDF namespace, writes package.yaml, and makes
// defs/, examples/ and tests/. With yes, it takes each default.
func initPackage(r reporter, in io.Reader, opts load.Options, yes bool) (int, error) {
	dir, err := os.Getwd()
	if err != nil {
		return exitBroken, fmt.Errorf("find the current folder: %w", err)
	}
	for _, name := range load.ManifestNames {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return exitBroken, fmt.Errorf("%s is already a package: it has %s", dir, name)
		}
	}
	pkg := nameFrom(filepath.Base(dir))
	if pkg == "" {
		pkg = "package"
	}
	full := pkg
	if scope := nameFrom(filepath.Base(filepath.Dir(dir))); scope != "" {
		full = "@" + scope + "/" + pkg
	}
	qs := []question{
		{"package name", full},
		{"version", "0.1.0"},
		{"authors", defaultAuthor()},
		{"rdf namespace", pkg},
	}
	if !yes {
		lines := bufio.NewScanner(in)
		for i := range qs {
			if err := ask(r.out, lines, &qs[i]); err != nil {
				return exitBroken, err
			}
		}
	}
	if qs[2].answer == "" {
		return exitBroken, errors.New("a package needs one author or more; run of-lang pkg init without -y, and give them")
	}
	if err := writePackage(dir, qs); err != nil {
		return exitBroken, err
	}
	_, ds, err := checkVersion(opts, dir, source.WithChange)
	if err != nil {
		return exitBroken, err
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(ds))
	}
	if r.json {
		return exitOK, writeJSON(r.out, map[string]any{"package": qs[0].answer, "made": []string{"package.yaml", "defs/", "examples/", "tests/"}})
	}
	return exitOK, writeLines(r.out, []string{"made package.yaml, defs/, examples/ and tests/"})
}

// ask asks one question. Enter, or the end of the input, takes the default.
func ask(out io.Writer, lines *bufio.Scanner, q *question) error {
	prompt := q.prompt + ": "
	if q.answer != "" {
		prompt += "(" + q.answer + ") "
	}
	if _, err := io.WriteString(out, prompt); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	if lines.Scan() {
		if a := strings.TrimSpace(lines.Text()); a != "" {
			q.answer = a
		}
		return nil
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("read the answer: %w", err)
	}
	_, err := io.WriteString(out, "\n")
	return err
}

// yamlText writes a string as a YAML scalar, with quotes only when YAML
// needs them.
func yamlText(s string) string {
	out, err := yaml.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	return strings.TrimSpace(string(out))
}

func writePackage(dir string, qs []question) error {
	var b strings.Builder
	fmt.Fprintf(&b, "package: %s\n", strconv.Quote(qs[0].answer))
	fmt.Fprintf(&b, "version: %s\n", yamlText(qs[1].answer))
	b.WriteString("authors:\n")
	for _, a := range strings.Split(qs[2].answer, ",") {
		if a = strings.TrimSpace(a); a != "" {
			fmt.Fprintf(&b, "  - %s\n", yamlText(a))
		}
	}
	fmt.Fprintf(&b, "rdfNamespace: %s\n", yamlText(qs[3].answer))
	if err := os.WriteFile(filepath.Join(dir, "package.yaml"), []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("write package.yaml: %w", err)
	}
	for _, sub := range []string{"defs", "examples", "tests"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return fmt.Errorf("make %s/: %w", sub, err)
		}
	}
	return nil
}
