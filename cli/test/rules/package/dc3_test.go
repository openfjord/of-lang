// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC3 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DC3" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC3"), func() {
		const docWithoutPath = `
			LendingRules:
			  is: Doc  # breaks DC3
		`

		It("rejects a doc without path", func(ctx SpecContext) {
			library := rules.Defs(docWithoutPath)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: doc LendingRules needs path:",
			))
		})

		//
		// ---
		//

		const pathToAFileOutsideDocsDefs = `
			LendingRules:
			  is: Doc
			  path: file:../../org/docs/lending.md  # breaks DC3
		`

		const pathToAFileOutsideDocsOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
		`

		const pathToAFileOutsideDocsOrgLending = `
			# Lending
		`

		It("rejects a path to a file outside docs", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, pathToAFileOutsideDocsDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", pathToAFileOutsideDocsOrgManifest),
				rules.File(".of-lang/packages/@acme/org/docs/lending.md", pathToAFileOutsideDocsOrgLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: ../../org/docs/lending.md is not in the docs/ folder of the package",
			))
		})

		//
		// ---
		//

		const pathToAFileThatDoesNotExist = `
			LendingRules:
			  is: Doc
			  path: file:../docs/nope.md  # breaks DC3
		`

		It("rejects a path to a file that does not exist", func(ctx SpecContext) {
			library := rules.Defs(pathToAFileThatDoesNotExist)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: ../docs/nope.md does not exist",
			))
		})

		//
		// ---
		//

		const pathToAFileThatIsNotMarkdownDefs = `
			LendingRules:
			  is: Doc
			  path: file:../docs/lending.txt  # breaks DC3
		`

		const pathToAFileThatIsNotMarkdownDocsLendingTxt = `
			Lending
		`

		It("rejects a path to a file that is not Markdown", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, pathToAFileThatIsNotMarkdownDefs),
				rules.File("docs/lending.txt", pathToAFileThatIsNotMarkdownDocsLendingTxt),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: ../docs/lending.txt is not a Markdown file (.md)",
			))
		})

		//
		// ---
		//

		const pathWithoutFileDefs = `
			LendingRules:
			  is: Doc
			  path: ../docs/lending.md  # breaks DC3
		`

		const pathWithoutFileLending = `
			# Lending
		`

		It("rejects a path without file", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, pathWithoutFileDefs),
				rules.File("docs/lending.md", pathWithoutFileLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: path of LendingRules starts with file:",
			))
		})

		//
		// ---
		//

		const docWithAPathDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const docWithAPathFines = `
			# Fines

			A late book costs a fine.
		`

		const docWithAPathLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("accepts a doc with a path", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docWithAPathDefs),
				rules.File("docs/fines.md", docWithAPathFines),
				rules.File("docs/lending.md", docWithAPathLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
