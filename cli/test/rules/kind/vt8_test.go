// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VT8 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks VT8" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("VT8"), func() {
		const notExampleThatTheValueTypeAllows = `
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
			  notExamples:
			    - 0
			    - 5  # breaks VT8

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a notExample that the value type allows", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(notExampleThatTheValueTypeAllows))
			Expect(result).To(rules.BreakRule("VT8",
				"VT8: Code allows its notExample 5",
			))
		})

		//
		// ---
		//

		const notExampleOfTextThatIsANumber = `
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
			  notExamples:
			    - 12  # breaks VT8

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a notExample of a text value type that is not text", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(notExampleOfTextThatIsANumber))
			Expect(result).To(rules.BreakRule("VT8",
				"VT8: Code is text, but its notExample 12 is not; write the notExample in quotes",
			))
		})

		//
		// ---
		//

		const emptyNotExamples = `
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
			  notExamples: []  # breaks VT8

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects an empty list of notExamples", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(emptyNotExamples))
			Expect(result).To(rules.BreakRule("VT8",
				"VT8: notExamples is a list of one or more values",
			))
		})

		//
		// ---
		//

		const notExamplesThatTheValueTypeRefuses = `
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
			  notExamples: [NOVEL, "12"]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("accepts notExamples that the value type does not allow", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(notExamplesThatTheValueTypeRefuses))
			Expect(result).To(rules.Pass())
		})
	})
})
