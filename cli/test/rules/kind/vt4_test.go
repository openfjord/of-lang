// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VT4 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks VT4" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("VT4"), func() {
		const valueThatTheNarrowerFieldDoesNotAllowDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code:
			      type: Code
			      maxLength: 5
			      optional: true

			Code:
			  is: ValueType
			  definition: A short code.
			  type: string
			  maxLength: 10

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const valueThatTheNarrowerFieldDoesNotAllowFacts = `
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
			    code: ABCDEF  # breaks VT4
		`

		It("rejects a value that the narrower field does not allow", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, valueThatTheNarrowerFieldDoesNotAllowDefs),
				rules.File("docs/examples/busy-week.of.yaml", valueThatTheNarrowerFieldDoesNotAllowFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT4",
				"FC4: code: \"ABCDEF\" is longer than 5 characters",
			))
		})

		//
		// ---
		//

		const valueThatTheValueTypeDoesNotAllowDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code:
			      type: Code
			      optional: true

			Code:
			  is: ValueType
			  definition: A short code.
			  type: string
			  maxLength: 10

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const valueThatTheValueTypeDoesNotAllowFacts = `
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
			    code: ABCDEFGHIJK  # breaks VT4
		`

		It("rejects a value that the value type does not allow", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, valueThatTheValueTypeDoesNotAllowDefs),
				rules.File("docs/examples/busy-week.of.yaml", valueThatTheValueTypeDoesNotAllowFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT4",
				"FC4: code: \"ABCDEFGHIJK\" is longer than 10 characters (from Code)",
			))
		})

		//
		// ---
		//

		const valueThatTheValueTypeAndTheFieldAllowDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code:
			      type: Code
			      maxLength: 5
			      optional: true

			Code:
			  is: ValueType
			  definition: A short code.
			  type: string
			  maxLength: 10

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const valueThatTheValueTypeAndTheFieldAllowFacts = `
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
			    code: ABC
		`

		It("accepts a value that the value type and the field allow", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, valueThatTheValueTypeAndTheFieldAllowDefs),
				rules.File("docs/examples/busy-week.of.yaml", valueThatTheValueTypeAndTheFieldAllowFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
