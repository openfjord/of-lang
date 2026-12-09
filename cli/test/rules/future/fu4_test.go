// SPDX-License-Identifier: Apache-2.0

package future

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FU4 in language/reference/future.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# warns" comment marks each line that the tool must
// report as a warning, and a "# breaks" comment each line that it must
// report as an error.
var _ = Describe("future", func() {

	Describe(rules.Rule("FU4"), func() {
		const onlyWarnings = `
			Shelf:
			  is: Kind  # warns
			  future: true
		`

		It("does not fail with only warnings", func(ctx SpecContext) {
			library := rules.Defs(onlyWarnings)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Warn(
				"warning KD1: Shelf needs definition:",
			))
		})

		//
		// ---
		//

		const warningsAndAnError = `
			Shelf:
			  is: Kind  # warns
			  future: true

			Room:
			  is: Kind  # breaks KD1
		`

		It("fails with an error, and reports the warnings with it", func(ctx SpecContext) {
			library := rules.Defs(warningsAndAnError)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD1",
				"warning KD1: Shelf needs definition:",
				"KD1: Room needs definition:",
			))
		})
	})
})
