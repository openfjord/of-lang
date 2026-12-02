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

	"github.com/alecthomas/kong"

	"github.com/openfjord/of-lang/cli/internal/dal"
	"github.com/openfjord/of-lang/cli/internal/model/check"
	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/facts"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/source"
	"github.com/openfjord/of-lang/cli/internal/model/suite"
)

// description comes before the commands in the help.
const description = `The modeling language's tool.

The commands work on the package of the current folder: the nearest folder,
this one or one above it, with a package.yaml. run works on the package that
holds its file of facts.

Exit codes: 0 everything passes, 1 problems found, 2 the tool could not run.`

// Exit codes.
const (
	exitOK       = 0
	exitProblems = 1
	exitBroken   = 2
)

// errUsage marks a command line the tool cannot make sense of.
var errUsage = errors.New("usage")

// cli is the command line: the flags that each command takes, and the
// commands. kong fills it from the arguments.
type cli struct {
	Dir      string           `short:"C" placeholder:"<dir>" help:"Run as if in <dir>."`
	Packages []string         `sep:"none" placeholder:"<dir>" help:"Where to look for dependencies; repeatable (default: the package's parent folder)."`
	Format   string           `enum:"text,json" default:"text" placeholder:"text|json" help:"Output format."`
	Version  kong.VersionFlag `help:"Print the tool's version."`

	Pkg     pkgCmd     `cmd:"" group:"package" help:"Make a package, or tell about it."`
	Package pkgCmd     `cmd:"" hidden:"" help:"The long form of pkg."`
	Check   checkCmd   `cmd:"" group:"package" help:"Check definitions, docs and the facts in examples/."`
	Test    testCmd    `cmd:"" group:"package" help:"Run the package's tests."`
	Explain explainCmd `cmd:"" group:"terms" help:"Each kind; one kind, value type or action; or how two kinds relate."`
	Run     runCmd     `cmd:"" group:"facts" help:"Derive facts and check the rules."`
	Why     whyCmd     `cmd:"" group:"facts" help:"One thing and the facts about it, or why one fact holds."`
}

type pkgCmd struct {
	Init pkgInitCmd `cmd:"" help:"Make a package in the current folder."`
	Info pkgInfoCmd `cmd:"" help:"The package: name, version, authors, what it defines, what it exports, and what it uses from each dependency."`
}

// pkgInfoCmd takes nothing.
type pkgInfoCmd struct{}

type pkgInitCmd struct {
	Yes bool `short:"y" help:"Take the default answers."`
}

type checkCmd struct {
	Dirs []string `arg:"" optional:"" sep:"none" name:"package-dir" help:"The packages to check (default: the package of the current folder)."`
}

type testCmd struct {
	Dir      string `arg:"" optional:"" name:"package-dir" help:"The package (default: the package of the current folder)."`
	Coverage bool   `help:"Which rules, links and kinds the tests use."`
}

type explainCmd struct {
	Names []string `arg:"" optional:"" sep:"none" name:"name" help:"A kind, value type or action; or two kinds."`
	Tree  bool     `help:"How the kinds extend each other."`
	Rules bool     `help:"Each constraint rule, each link count and each id."`
	Value *string  `placeholder:"<value>" help:"Whether a value is a value of the value type."`
}

type runCmd struct {
	Facts   string `arg:"" name:"facts.yaml" help:"The file of facts."`
	Against string `placeholder:"<before.yaml>" help:"What changes from the other file of facts."`
}

type whyCmd struct {
	Thing      string `arg:"" name:"thing" help:"The id of a thing."`
	LinkOrKind string `arg:"" optional:"" name:"link-or-kind" help:"A link or a kind of the thing."`
	Object     string `arg:"" optional:"" name:"object" help:"The thing at the other end of the link."`
	Facts      string `placeholder:"<facts.yaml>" help:"The file of facts (default: the files in examples/ that the rules accept)."`
}

// exited is what the exit function that run gives kong panics with, so that
// --help and --version return from run instead of ending the process.
type exited int

func main() {
	code, err := run(os.Args[1:], os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "of-lang:", err)
		var pe *kong.ParseError
		if errors.As(err, &pe) {
			pe.Context.Kong.Stdout = os.Stderr
			_ = pe.Context.PrintUsage(true)
		}
		os.Exit(exitBroken)
	}
	os.Exit(code)
}

// newParser makes the parser of the command line, which fills c.
func newParser(c *cli, out io.Writer) (*kong.Kong, error) {
	return kong.New(c,
		kong.Name("of-lang"),
		kong.Description(description),
		kong.Writers(out, os.Stderr),
		kong.Exit(func(code int) { panic(exited(code)) }),
		kong.Vars{"version": "of-lang " + toolVersion()},
		kong.ExplicitGroups([]kong.Group{
			{Key: "package", Title: "The package"},
			{Key: "terms", Title: "Its terms"},
			{Key: "facts", Title: "Its facts"},
		}),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true}),
	)
}

// commandName is the command that kong found, without its arguments, such
// as "pkg info".
func commandName(ctx *kong.Context) string {
	var words []string
	for _, w := range strings.Fields(ctx.Command()) {
		if !strings.HasPrefix(w, "<") {
			words = append(words, w)
		}
	}
	return strings.Join(words, " ")
}

func run(args []string, in io.Reader, out io.Writer) (code int, err error) {
	var c cli
	parser, err := newParser(&c, out)
	if err != nil {
		return exitBroken, fmt.Errorf("the command line: %w", err)
	}
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(exited)
			if !ok {
				panic(r)
			}
			code, err = int(e), nil
		}
	}()
	ctx, err := parser.Parse(args)
	if err != nil {
		return exitBroken, err
	}
	if c.Dir != "" {
		back, err := os.Getwd()
		if err != nil {
			return exitBroken, fmt.Errorf("find the current folder: %w", err)
		}
		if err := os.Chdir(c.Dir); err != nil {
			return exitBroken, fmt.Errorf("-C: %w", err)
		}
		defer func() { _ = os.Chdir(back) }()
	}
	name := commandName(ctx)
	h, ok := routes(&c)[name]
	if !ok {
		return exitBroken, fmt.Errorf("unknown command %q: %w", name, errUsage)
	}
	return h(env{
		r:    reporter{out: out, json: c.Format == "json"},
		in:   in,
		opts: load.Options{Files: files(), SearchDirs: c.Packages},
	})
}

// files gives the model its access to the file system.
func files() source.Files {
	return source.Files{ReadFile: dal.ReadFile, ReadDir: dal.ReadDir, Exists: dal.Exists, Abs: dal.Abs}
}

// prepared is a loaded package ready to run.
type prepared struct {
	files  source.Files
	loaded load.Loaded
	strata [][]lang.QName
}

// prepare loads and checks a package, as the version with its pending
// change. Diagnostics mean it cannot be run.
func prepare(opts load.Options, dir string) (prepared, []diag.Diagnostic, error) {
	opts.Version = source.WithChange
	l, ds, err := load.Package(dir, opts)
	if err != nil || len(ds) > 0 {
		return prepared{files: opts.Files, loaded: l}, ds, err
	}
	if ds := check.World(opts.Files, l.World); len(ds) > 0 {
		return prepared{files: opts.Files, loaded: l}, ds, nil
	}
	strata, ds := engine.Stratify(l.World)
	return prepared{files: opts.Files, loaded: l, strata: strata}, diag.Sorted(ds), nil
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
	ds = check.World(opts.Files, l.World)
	for _, path := range l.World.Packages[l.World.Root].Examples {
		_, fds, err := facts.Read(opts.Files, l, path)
		if err != nil {
			return l, nil, err
		}
		ds = append(ds, fds...)
	}
	return l, diag.Sorted(ds), nil
}

// checkPackages checks each package. A package with a pending change is checked
// twice, with the change and without it; a problem only the version without
// the change has says so.
func checkPackages(r reporter, opts load.Options, dirs []string) (int, error) {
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
	f, ds, err := facts.Read(p.files, p.loaded, path)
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

func runFile(r reporter, opts load.Options, path string) (int, error) {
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
func packageRef(w lang.World, name string) (lang.Ref, bool) {
	d, ok := w.Packages[w.Root].Defs[name]
	switch {
	case !ok:
		return lang.Ref{}, false
	case d.InverseOf != "":
		return lang.Ref{Sort: lang.SortLink, Q: lang.QName{Pkg: w.Root, Name: d.InverseOf}, Inverted: true}, true
	default:
		return lang.Ref{Sort: d.Sort, Q: lang.QName{Pkg: w.Root, Name: name}}, true
	}
}

// runAgainst runs two files of facts in the package that holds the second, and
// tells what changes from the first to the second.
func runAgainst(r reporter, opts load.Options, before, after string) (int, error) {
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
	f, ds, err := facts.Read(p.files, p.loaded, after)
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

func testPackage(r reporter, opts load.Options, dir string, coverage bool) (int, error) {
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
	outcomes, ds, err := suite.Run(p.files, p.loaded, p.strata)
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
