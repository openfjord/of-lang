// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC6 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DC6" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC6"), func() {
		const exportOfADocManifest = `
			package: "@acme/library"  # breaks DC6
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  kinds: [LendingRules]
		`

		const exportOfADocDefs = `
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

		const exportOfADocFines = `
			# Fines

			A late book costs a fine.
		`

		const exportOfADocLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("rejects an export of a doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportOfADocManifest),
				rules.File(rules.DefsPath, exportOfADocDefs),
				rules.File("docs/fines.md", exportOfADocFines),
				rules.File("docs/lending.md", exportOfADocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC6",
				"PK11: exports LendingRules as a Kind, but it is a Doc",
			))
		})

		//
		// ---
		//

		const docThatThePackageDoesNotExportManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  kinds: [Book]
		`

		const docThatThePackageDoesNotExportDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md
		`

		const docThatThePackageDoesNotExportFines = `
			# Fines

			A late book costs a fine.
		`

		const docThatThePackageDoesNotExportLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("accepts a doc that the package does not export", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, docThatThePackageDoesNotExportManifest),
				rules.File(rules.DefsPath, docThatThePackageDoesNotExportDefs),
				rules.File("docs/fines.md", docThatThePackageDoesNotExportFines),
				rules.File("docs/lending.md", docThatThePackageDoesNotExportLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
