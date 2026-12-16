// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FD5 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FD5" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("FD5"), func() {
		const constThatTheFieldDoesNotAllow = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    kindOfBook:
			      type: string  # breaks FD5
			      maxLength: 2
			      const: book

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects const that the field does not allow", func(ctx SpecContext) {
			library := rules.Defs(constThatTheFieldDoesNotAllow)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD5",
				"FD5: Book.kindOfBook: const \"book\" is longer than 2 characters",
			))
		})

		//
		// ---
		//

		const defaultThatTheFieldDoesNotAllow = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages:
			      type: integer  # breaks FD5
			      minimum: 1
			      default: 0

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a default that the field does not allow", func(ctx SpecContext) {
			library := rules.Defs(defaultThatTheFieldDoesNotAllow)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD5",
				"FD5: Book.pages: default 0 is below the minimum 1",
			))
		})

		//
		// ---
		//

		const enumValueThatTheTypeDoesNotAllow = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages:
			      type: integer  # breaks FD5
			      enum: [few, many]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects an enum value that the type does not allow", func(ctx SpecContext) {
			library := rules.Defs(enumValueThatTheTypeDoesNotAllow)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FD5",
				"FD5: Book.pages: enum value few is not of type integer",
				"FD5: Book.pages: enum value many is not of type integer",
			))
		})

		//
		// ---
		//

		const enumDefaultAndConstThatTheFieldAllowsDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    kindOfBook:
			      type: string
			      const: book
			      optional: true
			    pages:
			      type: integer
			      enum: [100, 200]
			      default: 100

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const enumDefaultAndConstThatTheFieldAllowsFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts an enum, default and const that the field allows", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, enumDefaultAndConstThatTheFieldAllowsDefs),
				rules.File("docs/examples/busy-week.of.yaml", enumDefaultAndConstThatTheFieldAllowsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
