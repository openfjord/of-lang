// SPDX-License-Identifier: Apache-2.0

package future

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FU3 in language/reference/future.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# warns" comment marks each line that the tool must
// report as a warning.
var _ = Describe("future", func() {

	Describe(rules.Rule("FU3"), func() {
		const problemInAFutureStatement = `
			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
			  future: true
			  fields:
			    label: { type: text }  # warns
		`

		It("warns about a problem in a future statement", func(ctx SpecContext) {
			library := rules.Defs(problemInAFutureStatement)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Warn(
				"warning FL9: text is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const problemThatNamesAFutureStatement = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  links:
			    holdsBook: at most 1  # warns

			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
			  future: true

			holdsBook:
			  is: Link
			  from: Shelf
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.
			  future: true
		`

		It("warns about a problem that names a future statement", func(ctx SpecContext) {
			library := rules.Defs(problemThatNamesAFutureStatement)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Warn(
				"warning KD15: Book counts holdsBook, which starts at Shelf, and Book is not a Shelf",
			))
		})

		//
		// ---
		//

		const futureRuleDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.

			holdsBook:
			  is: Link
			  from: Shelf
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.

			shelfHoldsOneBook:
			  is: Rule
			  type: constraint
			  future: true
			  says: Each shelf holds one book at most.
			  match:
			    - kind: { name: Shelf, as: $shelf }
			  filter:
			    - count:
			        match:
			          - link: holdsBook
			            from: $shelf
			            to: Book
			      is above:
			        value: 1
			  message: "{$shelf} holds more than one book."
		`

		const futureRuleFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Shelf, holdsBook]

			dune:
			  is: Fact
			  kind: Book

			emma:
			  is: Fact
			  kind: Book

			oak:
			  is: Fact
			  kind: Shelf
			  links:
			    holdsBook: [dune, emma]
		`

		It("warns when a future rule rejects facts", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, futureRuleDefs),
				rules.File("docs/examples/busy-week.of.yaml", futureRuleFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.Warn(
				"warning rejected by shelfHoldsOneBook: oak holds more than one book.",
			))
		})

		//
		// ---
		//

		const futureRuleTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Shelf, holdsBook, shelfHoldsOneBook]

			twoBooksOnAShelf:
			  is: Test
			  says: A shelf holds two books, and nothing rejects it.
			  facts:
			    - { name: dune, kind: Book }
			    - { name: emma, kind: Book }
			    - name: oak
			      kind: Shelf
			      links:
			        holdsBook: [dune, emma]
			  expect:
			    rejected: []
		`

		It("warns about a test that fails because of a future rule", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, futureRuleDefs),
				rules.File("tests/shelves.of.yaml", futureRuleTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Warn(
				"warning test twoBooksOnAShelf: rejected unexpectedly by shelfHoldsOneBook: oak holds more than one book.",
			))
		})
	})
})
