// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// VT6 of language/reference/kind.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("kind", func() {

	Describe(rules.Rule("VT6"), func() {
		const fieldThatAddsAKeywordToAValueTypeWithOneof = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    binding:
			      type: Binding  # breaks VT6
			      maxLength: 5

			Binding:
			  is: ValueType
			  definition: How the book is bound.
			  oneOf:
			    - { type: string }
			    - { type: integer }
		`

		It("rejects a field that adds a keyword to a value type with oneOf", func(ctx SpecContext) {
			library := rules.Defs(fieldThatAddsAKeywordToAValueTypeWithOneof)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT6",
				"VT6: Book.binding names Binding, which has oneOf, so it adds only optional or default, not maxLength",
			))
		})

		//
		// ---
		//

		const fieldThatAddsOptionalToAValueTypeWithOneofDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    binding:
			      type: Binding
			      optional: true

			Binding:
			  is: ValueType
			  definition: How the book is bound.
			  oneOf:
			    - { type: string }
			    - { type: integer }
		`

		const fieldThatAddsOptionalToAValueTypeWithOneofFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts a field that adds optional to a value type with oneOf", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldThatAddsOptionalToAValueTypeWithOneofDefs),
				rules.File("examples/busy-week.of.yaml", fieldThatAddsOptionalToAValueTypeWithOneofFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
