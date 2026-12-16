// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FD4 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FD4" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("FD4"), func() {
		const formatThatTheLanguageDoesNotHave = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    contact:
			      type: string  # breaks FD4
			      format: email
		`

		It("rejects format that the language does not have", func(ctx SpecContext) {
			library := rules.Defs(formatThatTheLanguageDoesNotHave)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD4",
				"FD4: format \"email\" is not one of date, date-time, duration, uri",
			))
		})

		//
		// ---
		//

		const patternThatIsNotARegularExpression = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    isbn:
			      type: string  # breaks FD4
			      pattern: "[0-9"
		`

		It("rejects a pattern that is not a regular expression", func(ctx SpecContext) {
			library := rules.Defs(patternThatIsNotARegularExpression)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD4",
				"FD4: pattern \"[0-9\" is not a valid regular expression: error parsing regexp: missing closing ]: `[0-9`",
			))
		})

		//
		// ---
		//

		const patternAndEachFormatDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    site:
			      type: string
			      format: uri
			      optional: true
			    loanTime:
			      type: string
			      format: duration
			      optional: true
			    added:
			      type: string
			      format: date-time
			      optional: true
			    printed:
			      type: string
			      format: date
			      optional: true
			    isbn:
			      type: string
			      pattern: "^[0-9]{13}$"
			      optional: true

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const patternAndEachFormatFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts a pattern and each format", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, patternAndEachFormatDefs),
				rules.File("docs/examples/busy-week.of.yaml", patternAndEachFormatFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
