// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TS16 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TS16" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS16"), func() {
		const conditionWithoutAComparisonWordDefs = `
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

		const conditionWithoutAComparisonWordTestsPatternOfYaml = `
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
			          - node: $book  # breaks TS16
			            field: title
			            looks like: Dune  # breaks TS16
		`

		It("rejects a condition without a comparison word", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, conditionWithoutAComparisonWordDefs),
				rules.File("tests/pattern.of.yaml", conditionWithoutAComparisonWordTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS16",
				"TS16: a condition needs a comparison word: one of [equals does not equal is above is below is at least is at most is one of], is a, is set or is not set",
				"TS16: looks like is not allowed here; allowed: [node field part is a is set is not set equals does not equal is above is below is at least is at most is one of]",
			))
		})

		//
		// ---
		//

		const isANextToAComparisonDefs = `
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

		const isANextToAComparisonTestsPatternOfYaml = `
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
			          - node: $book  # breaks TS16
			            is a: ReferenceBook
			            equals:
			              value: book/dune
		`

		It("rejects is a next to a comparison", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, isANextToAComparisonDefs),
				rules.File("tests/pattern.of.yaml", isANextToAComparisonTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS16",
				"TS16: a condition has one comparison word, not [is a equals]",
			))
		})

		//
		// ---
		//

		const isAThatNamesALinkDefs = `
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

		const isAThatNamesALinkTestsPatternOfYaml = `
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
			            is a: lentBook  # breaks TS16
		`

		It("rejects is a that names a link", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, isAThatNamesALinkDefs),
				rules.File("tests/pattern.of.yaml", isAThatNamesALinkTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS16",
				"TS16: lentBook is a Link, not a Kind",
			))
		})

		//
		// ---
		//

		const isSetWithoutAFieldDefs = `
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

		const isSetWithoutAFieldTestsPatternOfYaml = `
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
			          - node: $book  # breaks TS16
			            is set: true
		`

		It("rejects is set without a field", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, isSetWithoutAFieldDefs),
				rules.File("tests/pattern.of.yaml", isSetWithoutAFieldTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS16",
				"TS16: is set needs field:",
			))
		})

		//
		// ---
		//

		const twoComparisonWordsDefs = `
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

		const twoComparisonWordsTestsPatternOfYaml = `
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
			          - node: $book  # breaks TS16
			            field: title
			            is set: true
			            is not set: true
		`

		It("rejects two comparison words", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, twoComparisonWordsDefs),
				rules.File("tests/pattern.of.yaml", twoComparisonWordsTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS16",
				"TS16: a condition has one comparison word, not [is set is not set]",
			))
		})

		//
		// ---
		//

		const conditionOfEachFormDefs = `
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

		const conditionOfEachFormTestsPatternOfYaml = `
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
			          - any of:
			              - node: $book
			                is a: ReferenceBook
			              - node: $book
			                field: pages
			                is above:
			                  value: 100
			          - at least one:
			              match:
			                - link: borrowedBy
			                  from: Loan
			                  to:   $member
			          - node: $book
			            field: pages
			            is one of:
			              values: [600, 700]
		`

		It("accepts a condition of each form", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, conditionOfEachFormDefs),
				rules.File("tests/pattern.of.yaml", conditionOfEachFormTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
