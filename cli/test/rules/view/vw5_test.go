// SPDX-License-Identifier: Apache-2.0

package view

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VW5 in language/reference/view.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# warns" comment marks each line that the tool must
// report as a warning, and a "# breaks" comment each line that it must
// report as an error.
var _ = Describe("view", func() {

	Describe(rules.Rule("VW5"), func() {
		const aBrokenView = `
			is: View
			show: Book  # warns
		`

		It("does not fail for a broken view", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aBrokenView)))
			Expect(result).To(rules.Warn(
				"warning VW2: show is a list of selectors",
			))
		})
	})
})
