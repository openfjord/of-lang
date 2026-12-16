// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FD1 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FD1" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("FD1"), func() {
		const fieldOfATypeThatIsNotImported = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    isbn:
			      type: Isbn  # breaks FD1
		`

		It("rejects a field of a type that is not imported", func(ctx SpecContext) {
			library := rules.Defs(fieldOfATypeThatIsNotImported)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD1",
				"FL9: Isbn is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const fieldWithAnUnknownKeyword = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    isbn:
			      type: string
			      unique: true  # breaks FD1
		`

		It("rejects a field with an unknown keyword", func(ctx SpecContext) {
			library := rules.Defs(fieldWithAnUnknownKeyword)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD1",
				"FD1: unique is not a schema keyword the language uses",
			))
		})

		//
		// ---
		//

		const minlengthThatIsNotAWholeNumber = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    isbn:
			      type: string
			      minLength: -1  # breaks FD1
		`

		It("rejects minLength that is not a whole number", func(ctx SpecContext) {
			library := rules.Defs(minlengthThatIsNotAWholeNumber)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD1",
				"FD1: minLength must be a whole number of zero or more",
			))
		})

		//
		// ---
		//

		const fieldWithEachKeywordDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    binding:
			      oneOf:
			        - { type: string, enum: [paper, cloth] }
			        - { type: integer }
			      optional: true
			    kindOfBook:
			      const: book
			      optional: true
			    shelf:
			      type: object
			      properties:
			        room: { type: string }
			        row: { type: integer, optional: true }
			      optional: true
			    tags:
			      type: array
			      items: { type: string }
			      optional: true
			    printed:
			      type: string
			      format: date
			      optional: true
			    genre:
			      enum: [fiction, history]
			      default: fiction
			    pages:
			      type: integer
			      minimum: 1
			      maximum: 5000
			      optional: true
			    isbn:
			      type: string
			      pattern: "^[0-9]{13}$"
			      minLength: 13
			      maxLength: 13
			      optional: true

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const fieldWithEachKeywordFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts a field with each keyword", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldWithEachKeywordDefs),
				rules.File("docs/examples/busy-week.of.yaml", fieldWithEachKeywordFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
