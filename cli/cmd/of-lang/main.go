// SPDX-License-Identifier: Apache-2.0

// Command of-lang checks packages written in the modeling language, tells
// what they define, runs their rules over facts, tells why a fact holds,
// compares two sets of facts, and runs a package's tests.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/check"
	"github.com/openfjord/of-lang/cli/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/facts"
	"github.com/openfjord/of-lang/cli/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model"
	"github.com/openfjord/of-lang/cli/internal/source"
	"github.com/openfjord/of-lang/cli/internal/suite"
)

const usage = `usage: of-lang [flags] <command> <args>

The commands work on the package of the current folder: the nearest folder,
this one or one above it, with a package.yaml. run works on the package that
holds its file of facts.

the package:
  pkg init [-y]                                make a package in the current folder
  pkg info                                     the package: name, version, authors, what it defines,
                                               what it exports, and what it uses from each dependency
  check [<package-dir>...]                     check definitions, docs and the facts in examples/
  test [<package-dir>] [--coverage]            run the package's tests

its terms:
  explain [--tree]                             each kind with its definition, or how the kinds extend each other
  explain --rules                              each constraint rule and each link count
  explain <Name>                               one kind, value type or action
  explain <ValueType> --value <value>          whether a value is a value of a value type
  explain <Kind> <Kind>                        whether one kind is the other, and the links that connect them

its facts:
  run <facts.yaml> [--against <before.yaml>]   derive facts and check the rules; with --against,
                                               what changes from the other file of facts
  why <thing> [<link-or-kind> [<object>]]      one thing and the facts about it, or why one fact holds

flags:
  -C <dir>              run as if in <dir>
  --facts <facts.yaml>  for why: the file of facts (default: the files in examples/ that the rules accept)
  --packages <dir>      where to look for dependencies (repeatable; default: the package's parent folder)
  --format text|json    output format (default: text)
  --version             print the tool's version
  --                    the arguments after it are not flags

pkg can also be written package.

exit codes: 0 everything passes, 1 problems found, 2 the tool could not run
`

// Exit codes.
const (
	exitOK       = 0
	exitProblems = 1
	exitBroken   = 2
)

// errUsage marks a command line the tool cannot make sense of.
var errUsage = errors.New("usage")

type options struct {
	format   string
	packages []string
	dir      string
	facts    string
	against  string
	value    string
	tree     bool
	rules    bool
	coverage bool
	yes      bool
	version  bool
	args     []string
	// set records each flag that the command line gives.
	set []string
}

// command is what a command takes: how many arguments, and which of the
// flags that only some commands have.
type command struct {
	min, max int
	flags    []string
}

var commands = map[string]command{
	"pkg init": {0, 0, []string{"-y"}},
	"pkg info": {0, 0, nil},
	"check":    {0, -1, nil},
	"test":     {0, 1, []string{"--coverage"}},
	"explain":  {0, 2, []string{"--tree", "--rules", "--value"}},
	"run":      {1, 1, []string{"--against"}},
	"why":      {1, 3, []string{"--facts"}},
}

// commandFlags are the flags that only some commands take.
var commandFlags = []string{"-y", "--tree", "--rules", "--value", "--facts", "--against", "--coverage"}

// groups are the words that start a command of two words, with the other
// spellings of each.
var groups = map[string]string{"pkg": "pkg", "package": "pkg"}

func main() {
	code, err := run(os.Args[1:], os.Stdin, os.Stdout)
	if err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprint(os.Stderr, usage)
		}
		fmt.Fprintln(os.Stderr, "of-lang:", err)
		os.Exit(exitBroken)
	}
	os.Exit(code)
}

func parseArgs(args []string) (options, error) {
	o := options{format: "text"}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--":
			// What follows is arguments, even when it starts with -.
			o.args = append(o.args, args[i+1:]...)
			i = len(args)
			continue
		case "--format", "--packages", "-C", "--facts", "--against", "--value":
			if i+1 >= len(args) {
				return o, fmt.Errorf("%s needs a value: %w", a, errUsage)
			}
			i++
			switch a {
			case "--format":
				o.format = args[i]
			case "--packages":
				o.packages = append(o.packages, args[i])
			case "-C":
				o.dir = args[i]
			case "--against":
				o.against = args[i]
			case "--value":
				o.value = args[i]
			default:
				o.facts = args[i]
			}
		case "--tree":
			o.tree = true
		case "--rules":
			o.rules = true
		case "--coverage":
			o.coverage = true
		case "-y", "--yes":
			a = "-y"
			o.yes = true
		case "-h", "--help":
			return o, errUsage
		case "--version":
			o.version = true
		default:
			o.args = append(o.args, a)
			continue
		}
		if strings.HasPrefix(a, "-") {
			o.set = append(o.set, a)
		}
	}
	if o.format != "text" && o.format != "json" {
		return o, fmt.Errorf("--format is text or json, not %q: %w", o.format, errUsage)
	}
	return o, nil
}

func run(args []string, in io.Reader, out io.Writer) (int, error) {
	o, err := parseArgs(args)
	if err != nil {
		return exitBroken, err
	}
	if o.version {
		_, err := fmt.Fprintln(out, "of-lang", toolVersion())
		return exitOK, err
	}
	if len(o.args) == 0 {
		return exitBroken, fmt.Errorf("no command: %w", errUsage)
	}
	name, rest := o.args[0], o.args[1:]
	if g, ok := groups[name]; ok {
		if len(rest) == 0 {
			return exitBroken, fmt.Errorf("%s needs a command, such as %s info: %w", name, name, errUsage)
		}
		name, rest = g+" "+rest[0], rest[1:]
	}
	c, ok := commands[name]
	if !ok {
		return exitBroken, fmt.Errorf("unknown command %q: %w", name, errUsage)
	}
	if len(rest) < c.min || c.max >= 0 && len(rest) > c.max {
		return exitBroken, fmt.Errorf("wrong number of arguments for %s: %w", name, errUsage)
	}
	for _, f := range o.set {
		if slices.Contains(commandFlags, f) && !slices.Contains(c.flags, f) {
			return exitBroken, fmt.Errorf("%s does not take %s: %w", name, f, errUsage)
		}
	}
	if o.dir != "" {
		back, err := os.Getwd()
		if err != nil {
			return exitBroken, fmt.Errorf("find the current folder: %w", err)
		}
		if err := os.Chdir(o.dir); err != nil {
			return exitBroken, fmt.Errorf("-C: %w", err)
		}
		defer func() { _ = os.Chdir(back) }()
	}
	r := reporter{out: out, json: o.format == "json"}
	opts := load.Options{SearchDirs: o.packages}
	switch name {
	case "pkg init":
		return cmdInit(r, in, o.yes)
	case "pkg info":
		return cmdModel(r, opts, "pkg info", o, nil)
	case "check":
		return cmdCheckArgs(r, opts, rest)
	case "run":
		if o.against != "" {
			return cmdDiff(r, opts, o.against, rest[0])
		}
		return cmdRun(r, opts, rest[0])
	case "test":
		dir := ""
		if len(rest) == 1 {
			dir = rest[0]
		}
		return cmdTest(r, opts, dir, o.coverage)
	case "why":
		if len(rest) == 1 {
			return cmdShow(r, opts, o.facts, rest[0])
		}
		return cmdWhy(r, opts, o.facts, rest)
	default:
		return cmdModel(r, opts, name, o, rest)
	}
}

// prepared is a loaded package ready to run.
type prepared struct {
	loaded load.Loaded
	strata [][]model.QName
}

// prepare loads and checks a package, as the version with its pending
// change. Diagnostics mean it cannot be run.
func prepare(opts load.Options, dir string) (prepared, []diag.Diagnostic, error) {
	opts.Version = source.WithChange
	l, ds, err := load.Package(dir, opts)
	if err != nil || len(ds) > 0 {
		return prepared{loaded: l}, ds, err
	}
	if ds := check.World(l.World); len(ds) > 0 {
		return prepared{loaded: l}, ds, nil
	}
	strata, ds := engine.Stratify(l.World)
	return prepared{loaded: l, strata: strata}, diag.Sorted(ds), nil
}

// checkVersion loads and checks one version of a package: its definitions,
// and each file of facts in its examples/. It does not run the rules over
// the facts; run does.
func checkVersion(opts load.Options, dir string, v source.Version) (load.Loaded, []diag.Diagnostic, error) {
	opts.Version = v
	l, ds, err := load.Package(dir, opts)
	if err != nil || len(ds) > 0 {
		return l, ds, err
	}
	ds = check.World(l.World)
	for _, path := range l.World.Packages[l.World.Root].Examples {
		_, fds, err := facts.Read(l, path)
		if err != nil {
			return l, nil, err
		}
		ds = append(ds, fds...)
	}
	return l, diag.Sorted(ds), nil
}

// cmdCheck checks each package. A package with a pending change is checked
// twice, with the change and without it; a problem only the version without
// the change has says so.
func cmdCheck(r reporter, opts load.Options, dirs []string) (int, error) {
	var all []diag.Diagnostic
	for _, dir := range dirs {
		l, ds, err := checkVersion(opts, dir, source.WithChange)
		if err != nil {
			return exitBroken, err
		}
		all = append(all, ds...)
		if !l.HasChange {
			continue
		}
		_, without, err := checkVersion(opts, dir, source.WithoutChange)
		if err != nil {
			return exitBroken, err
		}
		for _, d := range without {
			if !slices.Contains(ds, d) {
				d.Message = "without the pending change: " + d.Message
				all = append(all, d)
			}
		}
	}
	all = relative(diag.Sorted(all))
	if err := r.diagnostics(all); err != nil {
		return exitBroken, err
	}
	if len(all) > 0 {
		return exitProblems, nil
	}
	return exitOK, nil
}

// runFacts loads a package and one facts file, then runs it. An import that
// the file does not use (FL20) does not keep the rules from running: it is
// among the problems of the result.
func runFacts(opts load.Options, dir, path string) (prepared, facts.File, engine.Result, []diag.Diagnostic, error) {
	p, ds, err := prepare(opts, dir)
	if err != nil || len(ds) > 0 {
		return p, facts.File{}, engine.Result{}, ds, err
	}
	f, ds, err := facts.Read(p.loaded, path)
	if err != nil || len(facts.Blocking(f, ds)) > 0 {
		return p, f, engine.Result{}, diag.Sorted(ds), err
	}
	res := engine.Run(p.loaded.World, p.strata, f.Graph)
	res.Problems = diag.Sorted(append(slices.Clone(f.Unused), res.Problems...))
	return p, f, res, nil, nil
}

// factsPackage returns the folder of the package that holds a file of facts.
func factsPackage(path string) (string, error) {
	return findPackage(filepath.Dir(path))
}

func cmdRun(r reporter, opts load.Options, path string) (int, error) {
	dir, err := factsPackage(path)
	if err != nil {
		return exitBroken, err
	}
	p, _, res, ds, err := runFacts(opts, dir, path)
	if err != nil {
		return exitBroken, err
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(ds))
	}
	if err := r.result(p.loaded.World, res); err != nil {
		return exitBroken, err
	}
	if len(res.Violations) > 0 || len(res.Problems) > 0 {
		return exitProblems, nil
	}
	return exitOK, nil
}

// packageRef finds a name among the definitions of the root package, for a
// derived link or kind that the file of facts does not need to import.
func packageRef(w model.World, name string) (model.Ref, bool) {
	d, ok := w.Packages[w.Root].Defs[name]
	switch {
	case !ok:
		return model.Ref{}, false
	case d.InverseOf != "":
		return model.Ref{Sort: model.SortLink, Q: model.QName{Pkg: w.Root, Name: d.InverseOf}, Inverted: true}, true
	default:
		return model.Ref{Sort: d.Sort, Q: model.QName{Pkg: w.Root, Name: name}}, true
	}
}

// cmdDiff runs two files of facts in the package that holds the second, and
// tells what changes from the first to the second.
func cmdDiff(r reporter, opts load.Options, before, after string) (int, error) {
	dir, err := factsPackage(after)
	if err != nil {
		return exitBroken, err
	}
	p, fa, a, ds, err := runFacts(opts, dir, before)
	if err != nil {
		return exitBroken, err
	}
	// diff shows no problems next to the changes, so an unused import in
	// either file stops it, as any other problem does.
	if len(ds) == 0 {
		ds = fa.Unused
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(ds))
	}
	f, ds, err := facts.Read(p.loaded, after)
	if err != nil {
		return exitBroken, err
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(diag.Sorted(ds)))
	}
	b := engine.Run(p.loaded.World, p.strata, f.Graph)
	if err := r.diff(p.loaded.World, a, b); err != nil {
		return exitBroken, err
	}
	return exitOK, nil
}

// findPackage returns the package folder for a command that names none: the
// nearest folder with a manifest, from start up.
func findPackage(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", start, err)
	}
	for {
		for _, name := range []string{"package.yaml", "package.yml"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				return dir, nil
			}
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", fmt.Errorf("no package.yaml in %s or a folder above it; of-lang pkg init makes one", start)
		}
		dir = up
	}
}

// cmdCheckArgs checks packages. With no argument, it checks the package of
// the current folder. A file of facts is for run.
func cmdCheckArgs(r reporter, opts load.Options, args []string) (int, error) {
	if len(args) == 0 {
		dir, err := findPackage(".")
		if err != nil {
			return exitBroken, err
		}
		return cmdCheck(r, opts, []string{relPath(dir)})
	}
	for _, a := range args {
		if info, err := os.Stat(a); err == nil && !info.IsDir() {
			return exitBroken, fmt.Errorf("check takes package folders; of-lang run %s runs the rules over a file of facts: %w", a, errUsage)
		}
	}
	return cmdCheck(r, opts, args)
}

// preparedHere loads and checks the package of the current folder. When it
// has problems, they are printed, and the exit code is not exitOK.
func preparedHere(r reporter, opts load.Options) (prepared, int, error) {
	dir, err := findPackage(".")
	if err != nil {
		return prepared{}, exitBroken, err
	}
	p, ds, err := prepare(opts, dir)
	if err != nil {
		return p, exitBroken, err
	}
	if len(ds) > 0 {
		return p, exitProblems, r.diagnostics(relative(ds))
	}
	return p, exitOK, nil
}

func cmdTest(r reporter, opts load.Options, dir string, coverage bool) (int, error) {
	if dir == "" {
		found, err := findPackage(".")
		if err != nil {
			return exitBroken, err
		}
		dir = found
	}
	p, ds, err := prepare(opts, dir)
	if err != nil {
		return exitBroken, err
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(ds))
	}
	outcomes, ds, err := suite.Run(p.loaded, p.strata)
	if err != nil {
		return exitBroken, err
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(ds))
	}
	for i := range outcomes {
		outcomes[i].File = relPath(outcomes[i].File)
	}
	if coverage {
		return exitOK, r.coverage(p.loaded.World, p.strata, outcomes)
	}
	if err := r.tests(outcomes); err != nil {
		return exitBroken, err
	}
	if slices.ContainsFunc(outcomes, func(o suite.Outcome) bool { return !suite.Passed(o) }) {
		return exitProblems, nil
	}
	return exitOK, nil
}

// relative shortens diagnostic paths to the working directory, so output reads
// the way the user typed the paths.
func relative(ds []diag.Diagnostic) []diag.Diagnostic {
	out := slices.Clone(ds)
	for i := range out {
		out[i].Pos.File = relPath(out[i].Pos.File)
	}
	return out
}

func relPath(path string) string {
	if path == "" {
		return path
	}
	wd, err := os.Getwd()
	if err != nil {
		return path
	}
	rel, err := filepath.Rel(wd, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path
	}
	return rel
}
