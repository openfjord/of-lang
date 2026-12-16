// SPDX-License-Identifier: Apache-2.0

package annotations

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AN3 in language/reference/annotations.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks ..." comment marks each line that the
// tool must report.
var _ = Describe("annotations", func() {

	Describe(rules.Rule("AN3"), func() {
		const annotationsThatLookLikeKeys = `
			Shelf:
			  is: Kind
			  annotations:
			    fields: "{ height: { type: string } }"
			    extends: Room
			  definition: A shelf in the reading room.

			nextToShelf:
			  is: Link
			  from: Shelf
			  to: Shelf
			  reads: "{from} is next to {to}"
			  definition: The shelf beside this shelf.
		`

		It("does not read annotations that look like keys", func(ctx SpecContext) {
			library := rules.Defs(annotationsThatLookLikeKeys)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const annotationsDoNotAddAField = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Shelf]

			shelfWithAHeight:
			  is: Test
			  says: An annotation does not give the shelf a field.
			  facts:
			    - name: shelf/a
			      kind: Shelf
			      fields:
			        height: "2m"  # breaks FC2
			  expect: {}
		`

		It("does not add the keys of annotations to the kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, annotationsThatLookLikeKeys),
				rules.File("tests/examples/shelves.of.yaml", annotationsDoNotAddAField),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("FC2",
				"FC2: height is not a field of Shelf",
			))
		})
	})
})
