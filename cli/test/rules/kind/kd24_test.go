// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD24 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD24" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD24"), func() {
		const markThatIsNotTrueOrFalse = `
			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  abstract: yes please  # breaks KD24
		`

		It("rejects abstract that is not true or false", func(ctx SpecContext) {
			library := rules.Defs(markThatIsNotTrueOrFalse)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD24",
				"KD24: abstract of Reader must be true or false",
			))
		})

		//
		// ---
		//

		const narrowerKindOfAKindWithNoFactsDefs = `
			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  abstract: true

			Member:
			  is: Kind
			  extends: Reader
			  definition: A person with a library card.
		`

		const narrowerKindOfAKindWithNoFactsFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts a fact of a kind that extends an abstract kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, narrowerKindOfAKindWithNoFactsDefs),
				rules.File("docs/examples/busy-week.of.yaml", narrowerKindOfAKindWithNoFactsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
