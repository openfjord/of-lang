// SPDX-License-Identifier: Apache-2.0

package view

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VW3 in language/reference/view.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# warns" comment marks each line that the tool must
// report as a warning.
var _ = Describe("view", func() {

	Describe(rules.Rule("VW3"), func() {
		const aViewWithItsStylesheet = `
			is: View
			stylesheet: printed
			show:
			  - { kind: Book }
		`

		const aStylesheet = `
			is: Stylesheet
			extends: hex
			style:
			  - select: { kind: Book }
			    color: crimson
		`

		It("accepts names that are there", func(ctx SpecContext) {
			result := rules.Check(ctx, library(
				rules.File("views/lending.yaml", aViewWithItsStylesheet),
				rules.File("views/printed.yaml", aStylesheet),
			))
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const aStylesheetOfTheTool = `
			is: View
			stylesheet: 2.5d
		`

		It("accepts a stylesheet that comes with the tool", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aStylesheetOfTheTool)))
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const aKindThatIsNotThere = `
			is: View
			show:
			  - { kind: Room }  # warns
		`

		It("warns of a definition that is not there", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aKindThatIsNotThere)))
			Expect(result).To(rules.Warn(
				"warning VW3: Room is not a definition that the package can use",
				"warning VW3: the selector chooses nothing",
			))
		})

		//
		// ---
		//

		const aStylesheetThatIsNotThere = `
			is: View
			stylesheet: printed  # warns
		`

		It("warns of a stylesheet that is not there", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aStylesheetThatIsNotThere)))
			Expect(result).To(rules.Warn(
				"warning VW3: printed is neither a stylesheet of views/ nor one of flat, hex, 2.5d",
			))
		})

		//
		// ---
		//

		const extendsAStylesheetOfViews = `
			is: Stylesheet
			extends: printed  # warns
		`

		It("warns of a stylesheet that extends one that is not of the tool", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/dark.yaml", extendsAStylesheetOfViews)))
			Expect(result).To(rules.Warn(
				"warning VW3: a stylesheet extends one of flat, hex, 2.5d, not printed",
			))
		})

		//
		// ---
		//

		const aSelectorThatChoosesNothing = `
			is: View
			show:
			  - { kind: Book, extends: Shelf }  # warns
		`

		It("warns of a selector that chooses nothing", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aSelectorThatChoosesNothing)))
			Expect(result).To(rules.Warn(
				"warning VW3: the selector chooses nothing",
			))
		})
	})
})
