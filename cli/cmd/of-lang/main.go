// SPDX-License-Identifier: Apache-2.0

// Command of-lang checks packages written in the modeling language, tells
// what they define, runs their rules over facts, tells why a fact holds,
// compares two sets of facts, and runs a package's tests and questions.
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

The commands without a <package-dir> work on the package of the current
folder: the nearest folder, this one or one above it, with a package.yaml.

commands:
  init [-y]                                  make a package in the current folder
  info                                       the name, version and authors of the package, and what it defines
  kinds [--tree]                             each kind with its definition, or how the kinds extend each other
  explain <Kind|ValueType>                   one kind or value type
  validate <ValueType> <value>               whether a value is a value of a value type
  path <Kind> <Kind>                         the links that connect one kind to another
  is-a <Kind> <Kind>                         whether one kind is the other kind, and why
  rules                                      each constraint and each link count
  show <fact-id>                             one fact, with what derivatives add to it
  why <subject> <link-or-kind> [object]      why one fact holds
  check [<package-dir>...]                   check definitions, docs and examples
  check <facts.yaml>                         run the rules over one file of facts
  test [<package-dir>] [--coverage]          run the package's tests and questions
  ask <question>                             run one question and print its answer
  exports                                    what the package exports
  deps                                       the packages it depends on, and what it uses from them
  run <package-dir> <facts.yaml>             derive facts and check constraints
  diff <package-dir> <before.yaml> <after.yaml>
                                             show what changes between two sets of facts
  version                                    print the tool's version

flags:
  -C <dir>              run as if in <dir>
  --facts <facts.yaml>  for show and why: the file of facts (default: the files in examples/ that the rules accept)
  --packages <dir>      where to look for dependencies (repeatable; default: the package's parent folder)
  --format text|json    output format (default: text)
  --                    the arguments after it are not flags, as in: validate Percent -- -5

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
	tree     bool
	coverage bool
	yes      bool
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
	"init":     {0, 0, []string{"-y"}},
	"info":     {0, 0, nil},
	"kinds":    {0, 0, []string{"--tree"}},
	"explain":  {1, 1, nil},
	"validate": {2, 2, nil},
	"path":     {2, 2, nil},
	"is-a":     {2, 2, nil},
	"rules":    {0, 0, nil},
	"show":     {1, 1, []string{"--facts"}},
	"why":      {2, 3, []string{"--facts"}},
	"check":    {0, -1, nil},
	"test":     {0, 1, []string{"--coverage"}},
	"ask":      {1, 1, nil},
	"exports":  {0, 0, nil},
	"deps":     {0, 0, nil},
	"run":      {2, 2, nil},
	"diff":     {3, 3, nil},
	"version":  {0, 0, nil},
}

// commandFlags are the flags that only some commands take.
var commandFlags = []string{"-y", "--tree", "--facts", "--coverage"}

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
		case "--format", "--packages", "-C", "--facts":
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
			default:
				o.facts = args[i]
			}
		case "--tree":
			o.tree = true
		case "--coverage":
			o.coverage = true
		case "-y", "--yes":
			a = "-y"
			o.yes = true
		case "-h", "--help":
			return o, errUsage
		case "--version":
			o.args = append(o.args, "version")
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
	if len(o.args) == 0 {
		return exitBroken, fmt.Errorf("no command: %w", errUsage)
	}
	name, rest := o.args[0], o.args[1:]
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
	case "version":
		_, err := fmt.Fprintln(out, "of-lang", toolVersion())
		return exitOK, err
	case "init":
		return cmdInit(r, in, o.yes)
	case "check":
		return cmdCheckArgs(r, opts, rest)
	case "run":
		return cmdRun(r, opts, rest[0], rest[1])
	case "diff":
		return cmdDiff(r, opts, rest[0], rest[1], rest[2])
	case "test":
		dir := ""
		if len(rest) == 1 {
			dir = rest[0]
		}
		return cmdTest(r, opts, dir, o.coverage)
	case "show":
		return cmdShow(r, opts, o.facts, rest[0])
	case "why":
		return cmdWhy(r, opts, o.facts, rest)
	case "ask":
		return cmdAsk(r, opts, rest[0])
	default:
		return cmdModel(r, opts, name, rest, o.tree)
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

// runFacts loads a package and one facts file, then runs it.
func runFacts(opts load.Options, dir, path string) (prepared, facts.File, engine.Result, []diag.Diagnostic, error) {
	p, ds, err := prepare(opts, dir)
	if err != nil || len(ds) > 0 {
		return p, facts.File{}, engine.Result{}, ds, err
	}
	f, ds, err := facts.Read(p.loaded, path)
	if err != nil || len(ds) > 0 {
		return p, f, engine.Result{}, diag.Sorted(ds), err
	}
	return p, f, engine.Run(p.loaded.World, p.strata, f.Graph), nil, nil
}

func cmdRun(r reporter, opts load.Options, dir, path string) (int, error) {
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

func cmdDiff(r reporter, opts load.Options, dir, before, after string) (int, error) {
	p, _, a, ds, err := runFacts(opts, dir, before)
	if err != nil {
		return exitBroken, err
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
			return "", fmt.Errorf("no package.yaml in %s or a folder above it; of-lang init makes one", start)
		}
		dir = up
	}
}

// cmdCheckArgs checks packages, or runs the rules over one file of facts.
// With no argument, it checks the package of the current folder.
func cmdCheckArgs(r reporter, opts load.Options, args []string) (int, error) {
	if len(args) == 0 {
		dir, err := findPackage(".")
		if err != nil {
			return exitBroken, err
		}
		return cmdCheck(r, opts, []string{relPath(dir)})
	}
	files := 0
	for _, a := range args {
		if info, err := os.Stat(a); err == nil && !info.IsDir() {
			files++
		}
	}
	switch {
	case files == 0:
		return cmdCheck(r, opts, args)
	case len(args) > 1:
		return exitBroken, fmt.Errorf("check takes package folders, or one file of facts: %w", errUsage)
	default:
		return cmdCheckFacts(r, opts, args[0])
	}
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

func cmdAsk(r reporter, opts load.Options, name string) (int, error) {
	p, code, err := preparedHere(r, opts)
	if err != nil || code != exitOK {
		return code, err
	}
	o, found, ds, err := suite.Ask(p.loaded, p.strata, name)
	switch {
	case err != nil:
		return exitBroken, err
	case !found:
		return exitBroken, fmt.Errorf("no question in tests/ is named %s", name)
	case len(ds) > 0:
		return exitProblems, r.diagnostics(relative(ds))
	}
	return exitOK, r.answer(o)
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
