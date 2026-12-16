// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FD9 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FD9" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("FD9"), func() {
		const emptyEnum = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: []  # breaks FD9
		`

		It("rejects an empty enum", func(ctx SpecContext) {
			library := rules.Defs(emptyEnum)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD9",
				"FD9: enum is a list of one or more values, all text or all numbers",
			))
		})

		//
		// ---
		//

		const enumOfTextAndNumbers = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: [fiction, 2]  # breaks FD9
		`

		It("rejects an enum of text and numbers", func(ctx SpecContext) {
			library := rules.Defs(enumOfTextAndNumbers)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD9",
				"FD9: the values of enum are all of one type; fiction is text, and 2 is a number",
			))
		})

		//
		// ---
		//

		const enumThatIsNotAList = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: fiction  # breaks FD9
		`

		It("rejects an enum that is not a list", func(ctx SpecContext) {
			library := rules.Defs(enumThatIsNotAList)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD9",
				"FD9: enum is a list of one or more values, all text or all numbers",
			))
		})

		//
		// ---
		//

		const enumWithAList = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: [fiction, [poetry, drama]]  # breaks FD9
		`

		It("rejects an enum with a list", func(ctx SpecContext) {
			library := rules.Defs(enumWithAList)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD9",
				"FD9: each value of enum is text or a number",
			))
		})

		//
		// ---
		//

		const enumWithAnObject = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: [fiction, { name: poetry }]  # breaks FD9
		`

		It("rejects an enum with an object", func(ctx SpecContext) {
			library := rules.Defs(enumWithAnObject)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD9",
				"FD9: each value of enum is text or a number",
			))
		})

		//
		// ---
		//

		const enumWithNull = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: [fiction, null]  # breaks FD9
		`

		It("rejects an enum with null", func(ctx SpecContext) {
			library := rules.Defs(enumWithNull)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD9",
				"FD9: each value of enum is text or a number",
			))
		})

		//
		// ---
		//

		const enumWithTrueAndFalse = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: [true, false]  # breaks FD9
		`

		It("rejects an enum with true and false", func(ctx SpecContext) {
			library := rules.Defs(enumWithTrueAndFalse)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD9",
				"FD9: each value of enum is text or a number",
				"FD9: each value of enum is text or a number",
			))
		})

		//
		// ---
		//

		const enumOfTextAndEnumOfNumbers = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: [fiction, poetry]
			    copies:
			      enum: [1, 2, 3]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("accepts an enum of text and an enum of numbers", func(ctx SpecContext) {
			library := rules.Defs(enumOfTextAndEnumOfNumbers)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const enumOfWholeNumbersAndFractions = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    rating:
			      enum: [1, 1.5, 2]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("accepts an enum of whole numbers and fractions", func(ctx SpecContext) {
			library := rules.Defs(enumOfWholeNumbersAndFractions)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
