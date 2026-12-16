// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC2 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC2"), func() {
		const linkToAFileThatDoesNotExistDefs = `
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

		const linkToAFileThatDoesNotExistFines = `
			# Fines

			A late book costs a [fine](fees.md). <!-- breaks DC2 -->
		`

		const linkToAFileThatDoesNotExistLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("rejects a link to a file that does not exist", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkToAFileThatDoesNotExistDefs),
				rules.File("docs/fines.md", linkToAFileThatDoesNotExistFines),
				rules.File("docs/lending.md", linkToAFileThatDoesNotExistLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC2",
				"DC2: fees.md does not exist",
			))
		})

		//
		// ---
		//

		const linkToAStatementThatTheFileDoesNotHaveDefs = `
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

		const linkToAStatementThatTheFileDoesNotHaveFines = `
			# Fines

			A late book costs a fine. See [shelves](../defs/library.of.yaml#Shelf). <!-- breaks DC2 -->
		`

		const linkToAStatementThatTheFileDoesNotHaveLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("rejects a link to a statement that the file does not have", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkToAStatementThatTheFileDoesNotHaveDefs),
				rules.File("docs/fines.md", linkToAStatementThatTheFileDoesNotHaveFines),
				rules.File("docs/lending.md", linkToAStatementThatTheFileDoesNotHaveLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC2",
				"DC2: ../defs/library.of.yaml has no statement Shelf",
			))
		})

		//
		// ---
		//

		const linksAndAnEmbedDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		const linksAndAnEmbedFines = `
			# Fines

			A late book costs a fine.

			![](../defs/library.of.yaml#Loan)

			![](../defs/library.of.yaml)
		`

		const linksAndAnEmbedLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("accepts links and an embed", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linksAndAnEmbedDefs),
				rules.File("docs/fines.md", linksAndAnEmbedFines),
				rules.File("docs/lending.md", linksAndAnEmbedLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const brokenLinkInTheReadmeReadmeMd = `
			# The library

			What a library holds: [books](defs/library.of.yaml#Novel). <!-- breaks DC2 -->
		`

		const brokenLinkInTheReadmeDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a link in the README to a statement that the file does not have", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, brokenLinkInTheReadmeDefs),
				rules.File("README.md", brokenLinkInTheReadmeReadmeMd),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC2",
				"DC2: defs/library.of.yaml has no statement Novel",
			))
		})
	})
})
