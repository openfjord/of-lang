// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// VT1 of language/reference/kind.md. The package of each case is a
// constant above the spec that runs it.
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
		`

		It("accepts a value type with a definition", func(ctx SpecContext) {
			library := rules.Defs(valueTypeWithADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
