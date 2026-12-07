// SPDX-License-Identifier: Apache-2.0

package pending

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PD2 in language/reference/pending.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PD2" comment marks each line that the
// tool must report.
var _ = Describe("pending", func() {

	Describe(rules.Rule("PD2"), func() {
		const updatedThatIsNotAStatement = `
			Member:
			  is: Kind
			  pending: { updated: true }  # breaks PD2
			  definition: A person with a library card.
		`

		It("rejects an updated that is not a statement", func(ctx SpecContext) {
			library := rules.Defs(updatedThatIsNotAStatement)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD2",
				"PD2: pending: updated: holds the whole statement as it was before the change",
			))
		})

		//
		// ---
		//

		const updatedWithPending = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  pending:
			    updated:
			      pending: { added: true }  # breaks PD2
			      definition: A person who reads.
		`

		It("rejects an updated with pending", func(ctx SpecContext) {
			library := rules.Defs(updatedWithPending)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD2",
				"PD2: pending: updated: holds the statement without pending",
			))
		})

		//
		// ---
		//

		const updateWithTheStatementBeforeTheChangeDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  pending:
			    updated:
			      definition: A person who reads.
		`

		const updateWithTheStatementBeforeTheChangeFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts an update with the statement before the change", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, updateWithTheStatementBeforeTheChangeDefs),
				rules.File("examples/busy-week.of.yaml", updateWithTheStatementBeforeTheChangeFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
