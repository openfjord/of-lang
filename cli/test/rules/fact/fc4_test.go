// SPDX-License-Identifier: Apache-2.0

package fact

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FC4 in language/reference/fact.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FC4" comment marks each line that the
// tool must report.
var _ = Describe("fact", func() {

	Describe(rules.Rule("FC4"), func() {
		const valueOfTheWrongTypeDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const valueOfTheWrongTypeFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: 5  # breaks FC4
		`

		It("rejects a value of the wrong type", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, valueOfTheWrongTypeDefs),
				rules.File("docs/examples/busy-week.of.yaml", valueOfTheWrongTypeFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC4",
				"FC4: title: 5 is not of type string",
			))
		})

		//
		// ---
		//

		const valueThatBreaksAValueTypeDefs = `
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

		const valueThatBreaksAValueTypeFacts = `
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
			    code: ABCDEFGHIJK  # breaks FC4
		`

		It("rejects a value that breaks a value type", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, valueThatBreaksAValueTypeDefs),
				rules.File("docs/examples/busy-week.of.yaml", valueThatBreaksAValueTypeFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC4",
				"FC4: code: \"ABCDEFGHIJK\" is longer than 10 characters (from Code)",
			))
		})

		//
		// ---
		//

		const valuesThatTheFieldsAllowDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    shelf:
			      type: object
			      properties:
			        room: { type: string }
			        row: { type: integer, optional: true }
			      optional: true
			    pages:
			      type: integer
			      minimum: 1
			      optional: true

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const valuesThatTheFieldsAllowFacts = `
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
			    pages: 300
			    shelf: { room: A }
		`

		It("accepts values that the fields allow", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, valuesThatTheFieldsAllowDefs),
				rules.File("docs/examples/busy-week.of.yaml", valuesThatTheFieldsAllowFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
