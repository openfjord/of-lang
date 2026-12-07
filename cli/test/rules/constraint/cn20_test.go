// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN20 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN20" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN20"), func() {
		const constraintWithNoMatchAndAPlaceholder = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			atLeastOneBook:
			  is: Rule
			  type: constraint
			  says: The library must hold one book or more.
			  filter:
			    - count:
			        match:
			          - kind: { name: Book }
			      is below:
			        value: 1
			  message: "{$book} must exist."  # breaks CN20
		`

		It("rejects a constraint with no match and a placeholder", func(ctx SpecContext) {
			library := rules.Defs(constraintWithNoMatchAndAPlaceholder)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN20",
				"CN20: the message names {$book}, but a constraint with no match has no variables; its message has no placeholders",
			))
		})

		//
		// ---
		//

		const constraintWithNoMatchAndNoFilter = `
			aRule:
			  is: Rule  # breaks CN20
			  type: constraint
			  says: Nothing.
			  message: Nothing.
		`

		It("rejects a constraint with no match and no filter", func(ctx SpecContext) {
			library := rules.Defs(constraintWithNoMatchAndNoFilter)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN20",
				"CN20: constraint aRule has no match, so it needs filter:",
			))
		})

		//
		// ---
		//

		const constraintWithNoMatch = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			atLeastOneBook:
			  is: Rule
			  type: constraint
			  says: The library must hold one book or more.
			  filter:
			    - count:
			        match:
			          - kind: { name: Book }
			      is below:
			        value: 1
			  message: The library must hold one book or more.
		`

		It("accepts a constraint with no match", func(ctx SpecContext) {
			library := rules.Defs(constraintWithNoMatch)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
