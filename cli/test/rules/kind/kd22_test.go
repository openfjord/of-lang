// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// KD22 of language/reference/kind.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD22"), func() {
		const unionWithAnId = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
			  id: "reader/{x}"  # breaks KD22
		`

		It("rejects a union with an id", func(ctx SpecContext) {
			library := rules.Defs(unionWithAnId)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD22",
				"KD22: Reader is a union, so it has no id; its listed kinds keep their own",
			))
		})

		//
		// ---
		//

		const narrowerKindWithAnIdOfItsOwnDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book/{title}"
			  fields:
			    title: { type: string }

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.
			  id: "reference/{title}"
		`

		const narrowerKindWithAnIdOfItsOwnFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts a narrower kind with an id of its own", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, narrowerKindWithAnIdOfItsOwnDefs),
				rules.File("examples/busy-week.of.yaml", narrowerKindWithAnIdOfItsOwnFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
