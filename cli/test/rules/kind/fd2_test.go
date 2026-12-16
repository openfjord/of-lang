// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FD2 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FD2" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("FD2"), func() {
		const fieldWithAdditionalproperties = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    shelf:
			      type: object
			      properties:
			        room: { type: string }
			      additionalProperties: false  # breaks FD2
		`

		It("rejects a field with additionalProperties", func(ctx SpecContext) {
			library := rules.Defs(fieldWithAdditionalproperties)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD2",
				"FD2: additionalProperties is not part of the language: parts that are not listed are always rejected",
			))
		})

		//
		// ---
		//

		const fieldWithAnyof = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    isbn:
			      anyOf:  # breaks FD2
			        - { type: string }
			        - { type: integer }
		`

		It("rejects a field with anyOf", func(ctx SpecContext) {
			library := rules.Defs(fieldWithAnyof)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD2",
				"FD2: anyOf is not part of the language: only oneOf combines schemas; put other logic in a constraint",
			))
		})

		//
		// ---
		//

		const fieldWithRequired = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    isbn:
			      type: string
			      required: [isbn]  # breaks FD2
		`

		It("rejects a field with required", func(ctx SpecContext) {
			library := rules.Defs(fieldWithRequired)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD2",
				"FD2: required is not part of the language: every field and part is required unless it says optional: true",
			))
		})

		//
		// ---
		//

		const fieldWithOneofDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    binding:
			      oneOf:
			        - { type: string }
			        - { type: integer }
			      optional: true

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const fieldWithOneofFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts a field with oneOf", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldWithOneofDefs),
				rules.File("docs/examples/busy-week.of.yaml", fieldWithOneofFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
