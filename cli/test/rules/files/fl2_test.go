// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL2 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL2" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL2"), func() {
		const misspelledKeyOfAKind = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  definiton: A reader.  # breaks FL2
		`

		It("rejects a misspelled key of a kind", func(ctx SpecContext) {
			library := rules.Defs(misspelledKeyOfAKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL2",
				"FL2: definiton is not allowed here; allowed: [is definition extends oneOf noFactsOfItsOwn examples notExamples fields links id tags docs]",
			))
		})

		//
		// ---
		//

		const unknownKeyOfAFactDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			referredBy:
			  is: Link
			  from: Member
			  to: Member
			  reads: "{from} was referred by {to}"
			  definition: The member who brought this member to the library.
		`

		const unknownKeyOfAFactFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  owner: ana  # breaks FL2
			  kind: Member
		`

		It("rejects an unknown key of a fact", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, unknownKeyOfAFactDefs),
				rules.File("docs/examples/busy-week.of.yaml", unknownKeyOfAFactFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL2",
				"FL2: owner is not allowed here; a fact has is, kind, fields and links",
			))
		})

		//
		// ---
		//

		const statementWithPending = `
			Shelf:
			  is: Kind
			  pending: { added: true }  # breaks FL2
			  definition: A shelf in the reading room.
		`

		It("rejects pending, which the language does not have", func(ctx SpecContext) {
			library := rules.Defs(statementWithPending)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL2",
				"FL2: pending is not allowed here; allowed: [is definition extends oneOf noFactsOfItsOwn examples notExamples fields links id tags docs]",
			))
		})
	})
})
