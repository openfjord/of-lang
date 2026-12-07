// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TS14 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TS14" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS14"), func() {
		const variableOfANestedBlockAtOneLinkEndOnlyDefs = `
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

		const variableOfANestedBlockAtOneLinkEndOnlyTestsPatternOfYaml = `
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
			                - kind: { name: Book, as: $other }  # breaks TS14
			                - link: lentBook
			                  from: $loan
			                  to:   $other
		`

		It("rejects a variable of a nested block at one link end only", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, variableOfANestedBlockAtOneLinkEndOnlyDefs),
				rules.File("tests/pattern.of.yaml", variableOfANestedBlockAtOneLinkEndOnlyTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS14",
				"TS14: $other is used at one place only; give that end its kind alone",
			))
		})

		//
		// ---
		//

		const kindItemWithoutAsInANestedBlockWithNoLinkItemsDefs = `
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

		const kindItemWithoutAsInANestedBlockWithNoLinkItemsTestsPatternOfYaml = `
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
			          - count:
			              match:
			                - kind: { name: Loan }
			            is at least:
			              value: 1
		`

		It("accepts a kind item without as in a nested block with no link items", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, kindItemWithoutAsInANestedBlockWithNoLinkItemsDefs),
				rules.File("tests/pattern.of.yaml", kindItemWithoutAsInANestedBlockWithNoLinkItemsTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
