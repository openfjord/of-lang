// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD2 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD2" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD2"), func() {
		const kindThatExtendsALink = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			Shelf:
			  is: Kind
			  extends: lentBook  # breaks KD2
			  definition: A shelf.
		`

		It("rejects a kind that extends a link", func(ctx SpecContext) {
			library := rules.Defs(kindThatExtendsALink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD2",
				"KD2: lentBook is a Link, not a Kind",
			))
		})

		//
		// ---
		//

		const kindThatExtendsItself = `
			Novel:
			  is: Kind  # breaks KD2
			  extends: Novel
			  definition: A long story.
		`

		It("rejects a kind that extends itself", func(ctx SpecContext) {
			library := rules.Defs(kindThatExtendsItself)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD2",
				"KD2: Novel extends itself through Novel",
			))
		})

		//
		// ---
		//

		const kindThatExtendsItselfThroughAnotherKind = `
			Novel:
			  is: Kind  # breaks KD2
			  extends: Story
			  definition: A long story.

			Story:
			  is: Kind  # breaks KD2
			  extends: Novel
			  definition: A told story.
		`

		It("rejects a kind that extends itself through another kind", func(ctx SpecContext) {
			library := rules.Defs(kindThatExtendsItselfThroughAnotherKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD2",
				"KD2: Novel extends itself through Story",
				"KD2: Story extends itself through Novel",
			))
		})

		//
		// ---
		//

		const kindThatExtendsAKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.
		`

		It("accepts a kind that extends a kind", func(ctx SpecContext) {
			library := rules.Defs(kindThatExtendsAKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
