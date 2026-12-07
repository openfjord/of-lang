// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// TS11 of language/reference/test.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS11"), func() {
		const partNextToANodeAloneDefs = `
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

		const partNextToANodeAloneTestsPatternOfYaml = `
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
			          - node: $book
			            part: room  # breaks TS11
			            is not set: true
		`

		It("rejects part next to a node alone", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, partNextToANodeAloneDefs),
				rules.File("tests/pattern.of.yaml", partNextToANodeAloneTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS11",
				"TS11: part goes only next to field",
			))
		})

		//
		// ---
		//

		const partThatTheSchemaDoesNotDefineDefs = `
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

		const partThatTheSchemaDoesNotDefineTestsPatternOfYaml = `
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
			          - node: $book  # breaks TS11
			            field: shelf
			            part: color
			            is set: true
		`

		It("rejects part that the schema does not define", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, partThatTheSchemaDoesNotDefineDefs),
				rules.File("tests/pattern.of.yaml", partThatTheSchemaDoesNotDefineTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS11",
				"TS11: the schema of shelf has no part [color]",
			))
		})

		//
		// ---
		//

		const partOfAnObjectFieldDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages: { type: integer, optional: true }
			    shelf:
			      optional: true
			      properties:
			        room: { type: string }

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

		const partOfAnObjectFieldTestsPatternOfYaml = `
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
			          - node: $book
			            field: shelf
			            part: room
			            equals:
			              value: A
		`

		It("accepts part of an object field", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, partOfAnObjectFieldDefs),
				rules.File("tests/pattern.of.yaml", partOfAnObjectFieldTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
