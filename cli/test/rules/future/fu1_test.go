// SPDX-License-Identifier: Apache-2.0

package future

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FU1 in language/reference/future.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FU1" comment marks each line that the
// tool must report.
var _ = Describe("future", func() {

	Describe(rules.Rule("FU1"), func() {
		const futureThatIsNotTrue = `
			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
			  future: yes  # breaks FU1
		`

		It("rejects future that is not true", func(ctx SpecContext) {
			library := rules.Defs(futureThatIsNotTrue)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FU1",
				"FU1: future takes only true",
			))
		})

		//
		// ---
		//

		const futureAsAnObject = `
			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
			  future: { reason: not yet }  # breaks FU1
		`

		It("rejects future as an object", func(ctx SpecContext) {
			library := rules.Defs(futureAsAnObject)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FU1",
				"FU1: future takes only true",
			))
		})

		//
		// ---
		//

		const futureThatIsTrue = `
			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
			  future: true
		`

		It("accepts future that is true", func(ctx SpecContext) {
			library := rules.Defs(futureThatIsTrue)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
