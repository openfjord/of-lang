// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VT2 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks VT2" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("VT2"), func() {
		const valueTypeNamedAsABuiltInType = `
			string:
			  is: ValueType  # breaks VT2
			  definition: Some text.
			  type: string
		`

		It("rejects a value type named as a built-in type", func(ctx SpecContext) {
			library := rules.Defs(valueTypeNamedAsABuiltInType)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT2",
				"VT2: string is a built-in type and cannot name a value type",
			))
		})

		//
		// ---
		//

		const valueTypeWithANameOfItsOwn = `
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

		It("accepts a value type with a name of its own", func(ctx SpecContext) {
			library := rules.Defs(valueTypeWithANameOfItsOwn)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
