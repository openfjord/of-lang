// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VT1 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks VT1" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("VT1"), func() {
		const valueTypeWithoutADefinition = `
			Isbn:
			  is: ValueType  # breaks VT1
			  type: string
		`

		It("rejects a value type without a definition", func(ctx SpecContext) {
			library := rules.Defs(valueTypeWithoutADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT1",
				"VT1: Isbn needs definition:",
			))
		})

		//
		// ---
		//

		const valueTypeWithADefinition = `
			Isbn:
			  is: ValueType
			  definition: The number of a book.
			  type: string

			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    isbn: { type: Isbn }

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("accepts a value type with a definition", func(ctx SpecContext) {
			library := rules.Defs(valueTypeWithADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
