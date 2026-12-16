// SPDX-License-Identifier: Apache-2.0

package annotations

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AN1 in language/reference/annotations.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AN1" comment marks each line that the
// tool must report.
var _ = Describe("annotations", func() {

	Describe(rules.Rule("AN1"), func() {
		const annotationsOnADefinition = `
			Shelf:
			  is: Kind
			  annotations:
			    docs.example.com/owner: reading-room
			    reviewed: "2026-12-01"
			  definition: A shelf in the reading room.

			nextToShelf:
			  is: Link
			  from: Shelf
			  to: Shelf
			  reads: "{from} is next to {to}"
			  definition: The shelf beside this shelf.
		`

		It("accepts annotations on a definition", func(ctx SpecContext) {
			library := rules.Defs(annotationsOnADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const annotationsAsAList = `
			Shelf:
			  is: Kind
			  annotations: [reading-room]  # breaks AN1
			  definition: A shelf in the reading room.
		`

		It("rejects annotations that are not an object", func(ctx SpecContext) {
			library := rules.Defs(annotationsAsAList)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AN1",
				"AN1: annotations is an object of keys and strings",
			))
		})

		//
		// ---
		//

		const valuesThatAreNotStrings = `
			Shelf:
			  is: Kind
			  annotations:
			    reviewed: 2026-12-01  # breaks AN1
			    count: 3              # breaks AN1
			    owners: [ana, ben]    # breaks AN1
			  definition: A shelf in the reading room.
		`

		It("rejects values that are not strings", func(ctx SpecContext) {
			library := rules.Defs(valuesThatAreNotStrings)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AN1",
				"AN1: annotation reviewed takes only a string: put the value in quotes",
				"AN1: annotation count takes only a string: put the value in quotes",
				"AN1: annotation owners takes only a string: put the value in quotes",
			))
		})

		//
		// ---
		//

		const shelfDefs = `
			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.

			nextToShelf:
			  is: Link
			  from: Shelf
			  to: Shelf
			  reads: "{from} is next to {to}"
			  definition: The shelf beside this shelf.
		`

		const annotationsOnAFact = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Shelf]

			shelf/a:
			  is: Fact
			  kind: Shelf
			  annotations: { inventory.example.com/row: "12" }
		`

		It("accepts annotations on a fact in docs/examples/", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, shelfDefs),
				rules.File("docs/examples/shelves.of.yaml", annotationsOnAFact),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const annotationsOnATest = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Shelf]

			oneShelf:
			  is: Test
			  annotations: { ci.example.com/slow: "true" }
			  says: One shelf breaks no rule.
			  facts:
			    - name: shelf/a
			      kind: Shelf
			  expect: {}
		`

		It("accepts annotations on a test", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, shelfDefs),
				rules.File("tests/examples/shelves.of.yaml", annotationsOnATest),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const annotationsOnAFactUnderATest = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Shelf]

			oneShelf:
			  is: Test
			  says: One shelf breaks no rule.
			  facts:
			    - name: shelf/a
			      kind: Shelf
			      annotations: { inventory.example.com/row: "12" }  # breaks TS19
			  expect: {}
		`

		It("rejects annotations on a fact under a test", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, shelfDefs),
				rules.File("tests/examples/shelves.of.yaml", annotationsOnAFactUnderATest),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS19",
				"TS19: annotations is not allowed here; a fact of oneShelf has name, kind, fields and links",
			))
		})
	})
})
