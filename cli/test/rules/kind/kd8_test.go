// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD8 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD8" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD8"), func() {
		const unionWithFields = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind  # breaks KD8
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
			  fields:
			    card: { type: string }
		`

		It("rejects a union with fields", func(ctx SpecContext) {
			library := rules.Defs(unionWithFields)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD8",
				"KD8: Reader is a union, so it has no fields; its listed kinds keep their own",
			))
		})

		//
		// ---
		//

		const unionWithoutFieldsWithListedKindsThatHaveFieldsDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  fields:
			    card: { type: string, optional: true }

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
		`

		const unionWithoutFieldsWithListedKindsThatHaveFieldsFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts a union without fields with listed kinds that have fields", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, unionWithoutFieldsWithListedKindsThatHaveFieldsDefs),
				rules.File("docs/examples/busy-week.of.yaml", unionWithoutFieldsWithListedKindsThatHaveFieldsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
