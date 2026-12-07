// SPDX-License-Identifier: Apache-2.0

package pending

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PD4 in language/reference/pending.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PD4" comment marks each line that the
// tool must report.
var _ = Describe("pending", func() {

	Describe(rules.Rule("PD4"), func() {
		const versionWithTheChangeThatBreaksARule = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Shelf:
			  is: Kind
			  pending: { removed: true }
			  definition: A shelf in the reading room.

			holdsBook:
			  is: Link
			  from: Shelf  # breaks PD4
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.
		`

		It("rejects a version with the change that breaks a rule", func(ctx SpecContext) {
			library := rules.Defs(versionWithTheChangeThatBreaksARule)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD4",
				"FL9: Shelf is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const versionWithoutTheChangeThatBreaksARule = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Shelf:
			  is: Kind
			  pending: { added: true }
			  definition: A shelf in the reading room.

			holdsBook:
			  is: Link
			  from: Shelf  # breaks PD4
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.
		`

		It("rejects a version without the change that breaks a rule", func(ctx SpecContext) {
			library := rules.Defs(versionWithoutTheChangeThatBreaksARule)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD4",
				"FL9: without the pending change: Shelf is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const versionsThatBothPass = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Shelf:
			  is: Kind
			  pending: { added: true }
			  definition: A shelf in the reading room.

			holdsBook:
			  is: Link
			  pending: { added: true }
			  from: Shelf
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.
		`

		It("accepts versions that both pass", func(ctx SpecContext) {
			library := rules.Defs(versionsThatBothPass)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
