// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD21 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD21" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD21"), func() {
		const fieldPartThatIsNotTextOrANumber = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book/{title}"  # breaks KD21
			  fields:
			    title: { type: boolean }

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a field part that is not text or a number", func(ctx SpecContext) {
			library := rules.Defs(fieldPartThatIsNotTextOrANumber)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD21",
				"KD21: the id of Book names title, which is not text or a whole number",
			))
		})

		//
		// ---
		//

		const linkPartWithNoCountOfExactly1 = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  id: "{lentBook}/loan"  # breaks KD21
			  links:
			    lentBook: at most 1

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		It("rejects a link part with no count of exactly 1", func(ctx SpecContext) {
			library := rules.Defs(linkPartWithNoCountOfExactly1)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD21",
				"KD21: the id of Loan names lentBook, which Loan does not count as exactly 1; a link part needs one thing at the other end",
			))
		})

		//
		// ---
		//

		const optionalFieldPart = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book/{title}"  # breaks KD21
			  fields:
			    title: { type: string, optional: true }

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects an optional field part", func(ctx SpecContext) {
			library := rules.Defs(optionalFieldPart)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD21",
				"KD21: the id of Book names title, which is optional and has no default; each part of an id needs a value",
			))
		})

		//
		// ---
		//

		const fieldPartWithADefaultDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book/{title}"
			  fields:
			    title: { type: string, optional: true, default: untitled }

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const fieldPartWithADefaultFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts a field part with a default", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldPartWithADefaultDefs),
				rules.File("docs/examples/busy-week.of.yaml", fieldPartWithADefaultFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
