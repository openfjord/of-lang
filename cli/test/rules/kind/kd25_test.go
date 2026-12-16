// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD25 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD25" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD25"), func() {
		const readerDefs = `
			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  noFactsOfItsOwn: true
			  fields:
			    name:
			      type: string

			Member:
			  is: Kind
			  extends: Reader
			  definition: A person with a library card.

			PartnerLibrary:
			  is: Kind
			  extends: Reader
			  definition: A library that borrows books from this one.
		`

		const factOfAKindWithNoFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Reader, Member]

			reader/zoe:  # breaks KD25
			  is: Fact
			  kind: Reader
			  fields:
			    name: Zoe

			member/ana:
			  is: Fact
			  kind: Member
			  fields:
			    name: Ana
		`

		It("rejects a fact of a kind with no facts of its own", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, readerDefs),
				rules.File("docs/examples/busy-week.of.yaml", factOfAKindWithNoFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD25",
				"KD25: Reader has no facts of its own; a fact names a kind that extends it",
			))
		})

		//
		// ---
		//

		const derivativeThatBecomesAKindWithNoFacts = `
			Patron:
			  is: Kind
			  definition: Anyone who comes into the library.

			Reader:
			  is: Kind
			  extends: Patron
			  definition: Anyone who can take a loan.
			  noFactsOfItsOwn: true

			Member:
			  is: Kind
			  extends: Reader
			  definition: A person with a library card.

			everyPatronIsAReader:
			  is: Rule
			  type: derivative
			  says: Each patron is a reader.
			  match:
			    - kind: { name: Patron, as: $patron }
			  derive:
			    - node: $patron  # breaks KD25
			      becomes: Reader
		`

		It("rejects a derivative that becomes a kind with no facts of its own", func(ctx SpecContext) {
			library := rules.Defs(derivativeThatBecomesAKindWithNoFacts)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD25",
				"KD25: Reader has no facts of its own; becomes names a kind that extends it",
			))
		})

		//
		// ---
		//

		const factOfANarrowerKindWithNoMark = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member, PartnerLibrary]

			member/ana:
			  is: Fact
			  kind: Member
			  fields:
			    name: Ana

			library/north:
			  is: Fact
			  kind: PartnerLibrary
			  fields:
			    name: North
		`

		It("accepts facts of the kinds that extend it, since the mark is not passed on", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, readerDefs),
				rules.File("docs/examples/busy-week.of.yaml", factOfANarrowerKindWithNoMark),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
