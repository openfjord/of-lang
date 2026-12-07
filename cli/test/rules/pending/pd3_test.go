// SPDX-License-Identifier: Apache-2.0

package pending

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PD3 in language/reference/pending.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PD3" comment marks each line that the
// tool must report.
var _ = Describe("pending", func() {

	Describe(rules.Rule("PD3"), func() {
		const updateThatChangesIs = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  pending:
			    updated:
			      is: ValueType  # breaks PD3
			      definition: A person who reads.
			      type: string
		`

		It("rejects an update that changes is", func(ctx SpecContext) {
			library := rules.Defs(updateThatChangesIs)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD3",
				"PD3: pending: updated: leaves out is: an update does not change what a statement is",
			))
		})

		//
		// ---
		//

		const updateThatKeepsIsDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  pending:
			    updated:
			      definition: A person who reads.
		`

		const updateThatKeepsIsFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts an update that keeps is", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, updateThatKeepsIsDefs),
				rules.File("examples/busy-week.of.yaml", updateThatKeepsIsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
