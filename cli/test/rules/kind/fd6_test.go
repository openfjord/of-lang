// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// FD6 of language/reference/kind.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("kind", func() {

	Describe(rules.Rule("FD6"), func() {
		const defaultOfNull = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    series:
			      type: string
			      default: null  # breaks FD6
		`

		It("rejects a default of null", func(ctx SpecContext) {
			library := rules.Defs(defaultOfNull)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD6",
				"FD6: there is no null; leave the value out instead",
			))
		})

		//
		// ---
		//

		const fieldWithTheValueNullDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
		`

		const fieldWithTheValueNullFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: null  # breaks FD6
		`

		It("rejects a field with the value null", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldWithTheValueNullDefs),
				rules.File("examples/busy-week.of.yaml", fieldWithTheValueNullFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD6",
				"FD6: there is no null; leave the value out instead",
			))
		})

		//
		// ---
		//

		const optionalFieldThatAFactLeavesOutDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    series:
			      type: string
			      optional: true
		`

		const optionalFieldThatAFactLeavesOutFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts an optional field that a fact leaves out", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, optionalFieldThatAFactLeavesOutDefs),
				rules.File("examples/busy-week.of.yaml", optionalFieldThatAFactLeavesOutFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
