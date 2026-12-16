// SPDX-License-Identifier: Apache-2.0

package operator

import "github.com/alecthomas/kong"

// description comes before the commands in the help.
const description = `The modeling language's tool.

The commands work on the package of the current folder: the nearest folder,
this one or one above it, with a package.of.yaml. run works on the package that
holds its file of facts.

Exit codes: 0 everything passes, 1 problems found, 2 the tool could not run.`

// cli is the command line: the flags that each command takes, and the
// commands. kong fills it from the arguments. Each command's struct has the
// fields of the controller's Args for the command, so one converts to the
// other.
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
	UI      uiCmd      `cmd:"" name:"ui" group:"package" help:"Show the package's definitions as a map in the browser, and edit them."`
	Docs    docsCmd    `cmd:"" group:"language" help:"The language's documentation: the list of pages, one page, one rule, or the lines that hold a text."`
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

type docsCmd struct {
	Name string `arg:"" optional:"" name:"page-or-rule" help:"A page, such as constraint, or the id of a rule, such as FL22 (default: the list of pages)."`
	Find string `placeholder:"<text>" help:"Each line of each page that holds the text, in any case."`
}

type uiCmd struct {
	Port     int  `default:"7070" help:"The port to listen on, at 127.0.0.1; 0 takes a free one."`
	NoWindow bool `name:"no-window" help:"Only serve the app; do not open a window on it."`
}
