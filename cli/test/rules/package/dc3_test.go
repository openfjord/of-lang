// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC3 in language/reference/package.md.
// Each It() runs of-lang on the files in the constants just above it.
// In those files, a "breaks DC3" comment marks each line that the tool must
// report. The first line of a doc with front matter is "---", so a comment
// "breaks DC3 on the first line" marks that line.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC3"), func() {
		const keyOtherThanDocDefs = `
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

		const keyOtherThanDocLending = `
			---
			doc: LendingRules
			tags: [lending]  # breaks DC3
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		It("rejects a key other than doc in the front matter", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, keyOtherThanDocDefs),
				rules.File("defs/lending.of.md", keyOtherThanDocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: tags is not allowed in the front matter of a doc; allowed: [doc]",
			))
		})

		//
		// ---
		//

		const frontMatterWithoutAnEndDefs = `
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

		const frontMatterWithoutAnEndLending = `
			---
			doc: LendingRules

			# Lending <!-- breaks DC3 on the first line -->

			A loan lends [a book](library.of.yaml#Book).
		`

		const frontMatterWithoutAnEndReadme = `
			# The library

			How the library lends books: [lending](defs/lending.of.md).
		`

		It("rejects front matter without a line of --- at its end", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, frontMatterWithoutAnEndDefs),
				rules.File("defs/lending.of.md", frontMatterWithoutAnEndLending),
				rules.File("README.md", frontMatterWithoutAnEndReadme),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: the front matter of a doc ends with a line of ---",
			))
		})

		//
		// ---
		//

		const frontMatterWithoutDocDefs = `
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

		const frontMatterWithoutDocLending = `
			---
			---
			# Lending <!-- breaks DC3 on the first line -->

			A loan lends [a book](library.of.yaml#Book).
		`

		const frontMatterWithoutDocReadme = `
			# The library

			How the library lends books: [lending](defs/lending.of.md).
		`

		It("rejects front matter without doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, frontMatterWithoutDocDefs),
				rules.File("defs/lending.of.md", frontMatterWithoutDocLending),
				rules.File("README.md", frontMatterWithoutDocReadme),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: the front matter of a doc needs doc:",
			))
		})

		//
		// ---
		//

		const docWithoutANameDefs = `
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

		const docWithoutANameLending = `
			---
			doc:  # breaks DC3
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		const docWithoutANameReadme = `
			# The library

			How the library lends books: [lending](defs/lending.of.md).
		`

		It("rejects doc without a name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docWithoutANameDefs),
				rules.File("defs/lending.of.md", docWithoutANameLending),
				rules.File("README.md", docWithoutANameReadme),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: doc is the name of the doc",
			))
		})

		//
		// ---
		//

		const namedDocDefs = `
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

		const namedDocLending = `
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		It("accepts front matter with doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, namedDocDefs),
				rules.File("defs/lending.of.md", namedDocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
