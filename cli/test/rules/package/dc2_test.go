// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC2 in language/reference/package.md.
// Each It() runs of-lang on the files in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC2"), func() {
		const linkToAFileThatDoesNotExistDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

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
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		It("rejects a link to a file that does not exist", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkToAFileThatDoesNotExistDefs),
				rules.File("defs/fines.of.md", linkToAFileThatDoesNotExistFines),
				rules.File("defs/lending.of.md", linkToAFileThatDoesNotExistLending),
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
			import:
			  - from: file:lending.of.md
			    use: [LendingRules]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const linkToAStatementThatTheFileDoesNotHaveFines = `
			# Fines

			A late book costs a fine. See [shelves](library.of.yaml#Shelf). <!-- breaks DC2 -->
		`

		const linkToAStatementThatTheFileDoesNotHaveLending = `
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		It("rejects a link to a statement that the file does not have", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkToAStatementThatTheFileDoesNotHaveDefs),
				rules.File("defs/fines.of.md", linkToAStatementThatTheFileDoesNotHaveFines),
				rules.File("defs/lending.of.md", linkToAStatementThatTheFileDoesNotHaveLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC2",
				"DC2: library.of.yaml has no statement Shelf",
			))
		})

		//
		// ---
		//

		const linksAndAnEmbedDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			Loan:
			  is: Kind
			  definition: One book lent to one member.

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

			![](library.of.yaml#Loan)

			![](library.of.yaml)
		`

		const linksAndAnEmbedLending = `
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		It("accepts links and an embed", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linksAndAnEmbedDefs),
				rules.File("defs/fines.of.md", linksAndAnEmbedFines),
				rules.File("defs/lending.of.md", linksAndAnEmbedLending),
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
