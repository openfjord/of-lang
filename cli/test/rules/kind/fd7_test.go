// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FD7 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FD7" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("FD7"), func() {
		const choiceOfOneofWithADefault = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    binding:
			      oneOf:
			        - { type: string, default: paper }  # breaks FD7
			        - { type: integer }
		`

		It("rejects a choice of oneOf with a default", func(ctx SpecContext) {
			library := rules.Defs(choiceOfOneofWithADefault)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD7",
				"FD7: a choice of oneOf has no default",
			))
		})

		//
		// ---
		//

		const choiceOfOneofWithOptional = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    binding:
			      oneOf:
			        - { type: string, optional: true }  # breaks FD7
			        - { type: integer }
		`

		It("rejects a choice of oneOf with optional", func(ctx SpecContext) {
			library := rules.Defs(choiceOfOneofWithOptional)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD7",
				"FD7: a choice of oneOf has no optional",
			))
		})

		//
		// ---
		//

		const valueThatMatchesTwoChoicesDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    binding:
			      oneOf:
			        - { type: string }
			        - { type: string, maxLength: 10 }
			      optional: true

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const valueThatMatchesTwoChoicesFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book

			book/emma:
			  is: Fact
			  kind: Book
			  fields:
			    title: Emma
			    binding: paper  # breaks FD7
		`

		It("rejects a value that matches two choices", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, valueThatMatchesTwoChoicesDefs),
				rules.File("docs/examples/busy-week.of.yaml", valueThatMatchesTwoChoicesFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD7",
				"FC4: binding: paper matches 2 choices of oneOf, not exactly one",
			))
		})

		//
		// ---
		//

		const valueThatMatchesOneChoiceDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    binding:
			      oneOf:
			        - { type: string, enum: [paper, cloth] }
			        - { type: integer }
			      optional: true

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const valueThatMatchesOneChoiceFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

			book/emma:
			  is: Fact
			  kind: Book
			  fields:
			    title: Emma
			    binding: paper
		`

		It("accepts a value that matches one choice", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, valueThatMatchesOneChoiceDefs),
				rules.File("docs/examples/busy-week.of.yaml", valueThatMatchesOneChoiceFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
