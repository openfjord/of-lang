// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VT3 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks VT3" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("VT3"), func() {
		const fieldThatChangesTheFormat = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    printed:
			      type: Day  # breaks VT3
			      format: date-time

			Day:
			  is: ValueType
			  definition: A day of the calendar.
			  type: string
			  format: date

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a field that changes the format", func(ctx SpecContext) {
			library := rules.Defs(fieldThatChangesTheFormat)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT3",
				"VT3: Book.printed widens the format of Day; a field may only narrow a value type",
			))
		})

		//
		// ---
		//

		const fieldThatWidensMaximum = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages:
			      type: Count  # breaks VT3
			      maximum: 200

			Count:
			  is: ValueType
			  definition: A number of things.
			  type: integer
			  minimum: 1
			  maximum: 100

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a field that widens maximum", func(ctx SpecContext) {
			library := rules.Defs(fieldThatWidensMaximum)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT3",
				"VT3: Book.pages widens the maximum of Count; a field may only narrow a value type",
			))
		})

		//
		// ---
		//

		const fieldThatWidensMaxlength = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code:
			      type: Code  # breaks VT3
			      maxLength: 20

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

		It("rejects a field that widens maxLength", func(ctx SpecContext) {
			library := rules.Defs(fieldThatWidensMaxlength)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT3",
				"VT3: Book.code widens the maxLength of Code; a field may only narrow a value type",
			))
		})

		//
		// ---
		//

		const fieldThatWidensMinimum = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages:
			      type: Count  # breaks VT3
			      minimum: 0

			Count:
			  is: ValueType
			  definition: A number of things.
			  type: integer
			  minimum: 1
			  maximum: 100

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a field that widens minimum", func(ctx SpecContext) {
			library := rules.Defs(fieldThatWidensMinimum)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT3",
				"VT3: Book.pages widens the minimum of Count; a field may only narrow a value type",
			))
		})

		//
		// ---
		//

		const fieldThatWidensMinlength = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code:
			      type: Code  # breaks VT3
			      minLength: 1

			Code:
			  is: ValueType
			  definition: A short code.
			  type: string
			  minLength: 2

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a field that widens minLength", func(ctx SpecContext) {
			library := rules.Defs(fieldThatWidensMinlength)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT3",
				"VT3: Book.code widens the minLength of Code; a field may only narrow a value type",
			))
		})

		//
		// ---
		//

		const fieldThatNarrowsAValueTypeDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    code:
			      type: Code
			      minLength: 3
			      maxLength: 5
			      optional: true

			Code:
			  is: ValueType
			  definition: A short code.
			  type: string
			  minLength: 2
			  maxLength: 10

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const fieldThatNarrowsAValueTypeFacts = `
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

		It("accepts a field that narrows a value type", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldThatNarrowsAValueTypeDefs),
				rules.File("docs/examples/busy-week.of.yaml", fieldThatNarrowsAValueTypeFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
