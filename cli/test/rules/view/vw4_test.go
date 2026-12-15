// SPDX-License-Identifier: Apache-2.0

package view

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VW4 in language/reference/view.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# warns" comment marks each line that the tool must
// report as a warning.
var _ = Describe("view", func() {

	Describe(rules.Rule("VW4"), func() {
		const anchors = `
			is: View
			stylesheet: printed
			anchors:
			  Shelf: { rightOf: Book }
		`

		const specificAnchors = `
			is: Stylesheet
			anchors:
			  Book: { x: 0, y: 0 }
			  Shelf: { rightOf: Book, gap: 40 }
		`

		It("accepts a view that places a box next to another, made specific by a stylesheet", func(ctx SpecContext) {
			result := rules.Check(ctx, library(
				rules.File("views/lending.yaml", anchors),
				rules.File("views/printed.yaml", specificAnchors),
			))
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const aPositionInAView = `
			is: View
			anchors:
			  Book: { x: 0, y: 0 }  # warns
		`

		It("warns of a position in a view", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aPositionInAView)))
			Expect(result).To(rules.Warn(
				"warning VW4: the anchor of Book in a view is next to a box, such as { rightOf: Service }; a position or a gap goes in a stylesheet",
			))
		})

		//
		// ---
		//

		const twoSides = `
			is: View
			anchors:
			  Shelf: { rightOf: Book, below: Book }  # warns
		`

		It("warns of an anchor next to a box on two sides", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", twoSides)))
			Expect(result).To(rules.Warn(
				"warning VW4: the anchor of Shelf is next to one box only, not rightOf and below",
			))
		})

		//
		// ---
		//

		const aBandInAView = `
			is: View
			anchors:
			  "@acme/library": { rightOf: Book }  # warns
		`

		It("warns of a view that places a package", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aBandInAView)))
			Expect(result).To(rules.Warn(
				"warning VW4: @acme/library is a package, which only a stylesheet places",
			))
		})

		//
		// ---
		//

		const aCircle = `
			is: View
			anchors:
			  Shelf: { rightOf: Book }
			  Book: { rightOf: Shelf }
		`

		It("warns of anchors that go round in a circle", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aCircle)))
			Expect(result).To(rules.Warn(
				"warning VW4: the anchors go round in a circle: Shelf → Book → Shelf",
			))
		})
	})
})
