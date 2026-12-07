// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TS12 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TS12" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS12"), func() {
		const matchWithNoItemsDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages: { type: integer, optional: true }
			    shelf:
			      optional: true

			Member:
			  is: Kind
			  definition: A person with a library card.
			  fields:
			    name: { type: Name, optional: true }

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			Name:
			  is: ValueType
			  definition: The name of a person.
		`

		const matchWithNoItemsTestsPatternOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, ReferenceBook, Member, Loan, lentBook, borrowedBy]

			anaBorrowsTheAtlas:
			  is: Test
			  says: Ana borrows the atlas. Nobody borrows Dune.
			  facts:
			    - name: member/ana
			      kind: Member
			      fields: { name: ana }
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: book/atlas
			      kind: ReferenceBook
			      fields: { title: Atlas, pages: 600, shelf: { room: A } }
			    - name: loan/1
			      kind: Loan
			      links: { lentBook: book/atlas, borrowedBy: member/ana }
			  expect:
			    matches:
			      - are:
			          - { $member: member/ana, $book: book/atlas, $loan: loan/1 }
			        match: []  # breaks TS12
			        filter:
			          - node: $book
			            field: title
			            is set: true
		`

		It("rejects a match with no items", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, matchWithNoItemsDefs),
				rules.File("tests/pattern.of.yaml", matchWithNoItemsTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS12",
				"TS12: match needs at least one item",
			))
		})

		//
		// ---
		//

		const nestedBlockWithoutMatchDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages: { type: integer, optional: true }
			    shelf:
			      optional: true

			Member:
			  is: Kind
			  definition: A person with a library card.
			  fields:
			    name: { type: Name, optional: true }

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			Name:
			  is: ValueType
			  definition: The name of a person.
		`

		const nestedBlockWithoutMatchTestsPatternOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, ReferenceBook, Member, Loan, lentBook, borrowedBy]

			anaBorrowsTheAtlas:
			  is: Test
			  says: Ana borrows the atlas. Nobody borrows Dune.
			  facts:
			    - name: member/ana
			      kind: Member
			      fields: { name: ana }
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: book/atlas
			      kind: ReferenceBook
			      fields: { title: Atlas, pages: 600, shelf: { room: A } }
			    - name: loan/1
			      kind: Loan
			      links: { lentBook: book/atlas, borrowedBy: member/ana }
			  expect:
			    matches:
			      - are:
			          - { $member: member/ana, $book: book/atlas, $loan: loan/1 }
			        match:
			          - kind: { name: Member, as: $member }
			          - kind: { name: Book, as: $book }
			          - kind: { name: Loan, as: $loan }
			          - link: borrowedBy
			            from: $loan
			            to:   $member
			          - link: lentBook
			            from: $loan
			            to:   $book
			        filter:
			          - node: $book
			            field: title
			            is set: true
			          - none:
			              filter:  # breaks TS12
			                - node: $book
			                  is a: ReferenceBook
		`

		It("rejects a nested block without match", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, nestedBlockWithoutMatchDefs),
				rules.File("tests/pattern.of.yaml", nestedBlockWithoutMatchTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS12",
				"TS12: match: is missing",
			))
		})

		//
		// ---
		//

		const nestedBlockWithMatchDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages: { type: integer, optional: true }
			    shelf:
			      optional: true

			Member:
			  is: Kind
			  definition: A person with a library card.
			  fields:
			    name: { type: Name, optional: true }

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			Name:
			  is: ValueType
			  definition: The name of a person.
		`

		const nestedBlockWithMatchTestsPatternOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, ReferenceBook, Member, Loan, lentBook, borrowedBy]

			anaBorrowsTheAtlas:
			  is: Test
			  says: Ana borrows the atlas. Nobody borrows Dune.
			  facts:
			    - name: member/ana
			      kind: Member
			      fields: { name: ana }
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: book/atlas
			      kind: ReferenceBook
			      fields: { title: Atlas, pages: 600, shelf: { room: A } }
			    - name: loan/1
			      kind: Loan
			      links: { lentBook: book/atlas, borrowedBy: member/ana }
			  expect:
			    matches:
			      - are:
			          - { $member: member/ana, $book: book/atlas, $loan: loan/1 }
			        match:
			          - kind: { name: Member, as: $member }
			          - kind: { name: Book, as: $book }
			          - kind: { name: Loan, as: $loan }
			          - link: borrowedBy
			            from: $loan
			            to:   $member
			          - link: lentBook
			            from: $loan
			            to:   $book
			        filter:
			          - node: $book
			            field: title
			            is set: true
			          - none:
			              match:
			                - kind: { name: Loan, as: $other }
			                - link: lentBook
			                  from: $other
			                  to:   $book
			              filter:
			                - node: $other
			                  does not equal:
			                    same as: $loan
		`

		It("accepts a nested block with match", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, nestedBlockWithMatchDefs),
				rules.File("tests/pattern.of.yaml", nestedBlockWithMatchTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
