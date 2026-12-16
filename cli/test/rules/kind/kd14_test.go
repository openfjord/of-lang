// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD14 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD14" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD14"), func() {
		const docsThatNamesAKind = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  docs: [Member]  # breaks KD14
		`

		It("rejects docs that name a kind", func(ctx SpecContext) {
			library := rules.Defs(docsThatNamesAKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD14",
				"KD14: Member is a Kind, not a Doc",
			))
		})

		//
		// ---
		//

		const docsThatNamesNothing = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  docs: [Rules]  # breaks KD14
		`

		It("rejects docs that name nothing", func(ctx SpecContext) {
			library := rules.Defs(docsThatNamesNothing)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD14",
				"FL9: Rules is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const docsThatNamesADocDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules]

			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.
			  docs: [LendingRules]

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
		`

		const docsThatNamesADocFines = `
			# Fines

			A late book costs a fine.
		`

		const docsThatNamesADocLending = `
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		const docsThatNamesADocFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts docs that name a doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docsThatNamesADocDefs),
				rules.File("defs/fines.of.md", docsThatNamesADocFines),
				rules.File("defs/lending.of.md", docsThatNamesADocLending),
				rules.File("docs/examples/busy-week.of.yaml", docsThatNamesADocFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
