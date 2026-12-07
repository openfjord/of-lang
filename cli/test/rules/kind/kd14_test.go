// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// KD14 of language/reference/kind.md. The package of each case is a
// constant above the spec that runs it.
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
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.
			  docs: [LendingRules]

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md
		`

		const docsThatNamesADocFines = `
			# Fines

			A late book costs a fine.
		`

		const docsThatNamesADocLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		const docsThatNamesADocFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts docs that name a Doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docsThatNamesADocDefs),
				rules.File("docs/fines.md", docsThatNamesADocFines),
				rules.File("docs/lending.md", docsThatNamesADocLending),
				rules.File("examples/busy-week.of.yaml", docsThatNamesADocFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
