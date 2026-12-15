// SPDX-License-Identifier: Apache-2.0

package view

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VW1 in language/reference/view.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# warns" comment marks each line that the tool must
// report as a warning.
var _ = Describe("view", func() {

	Describe(rules.Rule("VW1"), func() {
		const aView = `
			is: View
			title: Lending
		`

		It("accepts a view", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aView)))
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		It("warns of a file named with capitals", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/Lending.yaml", aView)))
			Expect(result).To(rules.Warn(
				"warning VW1: a file of views/ is named with lowercase letters, digits and hyphens, starting with a letter, and ends in .yaml",
			))
		})

		//
		// ---
		//

		const noIs = `
			title: Lending  # warns
		`

		It("warns of a file that does not say what it is", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", noIs)))
			Expect(result).To(rules.Warn(
				"warning VW1: a file of views/ says what it is, with is: View or is: Stylesheet",
			))
		})

		//
		// ---
		//

		const anotherIs = `
			is: Map  # warns
		`

		It("warns of an is that is neither View nor Stylesheet", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", anotherIs)))
			Expect(result).To(rules.Warn(
				"warning VW1: is is View or Stylesheet, not Map",
			))
		})
	})
})
