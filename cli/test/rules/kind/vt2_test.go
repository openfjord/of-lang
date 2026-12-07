// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// VT2 of language/reference/kind.md. The package of each case is a
// constant above the spec that runs it.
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
		`

		It("accepts a value type with a name of its own", func(ctx SpecContext) {
			library := rules.Defs(valueTypeWithANameOfItsOwn)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
