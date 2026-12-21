// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VT7 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks VT7" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("VT7"), func() {
		const exampleThatTheValueTypeRefuses = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code: { type: Code }

			Code:
			  is: ValueType
			  definition: A short code.
			  type: string
			  pattern: "^[a-z]+$"
			  examples:
			    - novel
			    - NOVEL  # breaks VT7

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects an example that the value type does not allow", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(exampleThatTheValueTypeRefuses))
			Expect(result).To(rules.BreakRule("VT7",
				"VT7: Code does not allow its example: \"NOVEL\" does not match ^[a-z]+$",
			))
		})

		//
		// ---
		//

		const emptyExamples = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code: { type: Code }

			Code:
			  is: ValueType
			  definition: A short code.
			  type: string
			  pattern: "^[a-z]+$"
			  examples: []  # breaks VT7

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects an empty list of examples", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(emptyExamples))
			Expect(result).To(rules.BreakRule("VT7",
				"VT7: examples is a list of one or more values",
			))
		})

		//
		// ---
		//

		const examplesThatTheValueTypeAllows = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code: { type: Code }

			Code:
			  is: ValueType
			  definition: A short code.
			  type: integer
			  minimum: 1
			  examples: [1, 200]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("accepts examples that the value type allows", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(examplesThatTheValueTypeAllows))
			Expect(result).To(rules.Pass())
		})
	})
})
