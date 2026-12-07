// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TS7 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TS7" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS7"), func() {
		const conditionWithANameThatIsNotAVariableDefs = `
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

		const conditionWithANameThatIsNotAVariableTestsPatternOfYaml = `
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
			          - node: book  # breaks TS7
			            field: title
			            is set: true
		`

		It("rejects a condition with a name that is not a variable", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, conditionWithANameThatIsNotAVariableDefs),
				rules.File("tests/pattern.of.yaml", conditionWithANameThatIsNotAVariableTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS7",
				"TS7: node: names a variable alone, not \"book\"",
			))
		})

		//
		// ---
		//

		const conditionWithAVariableThatHasNoKindItemDefs = `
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

		const conditionWithAVariableThatHasNoKindItemTestsPatternOfYaml = `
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
			          - node: $nobody  # breaks TS7
			            field: title
			            is set: true
		`

		It("rejects a condition with a variable that has no kind item", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, conditionWithAVariableThatHasNoKindItemDefs),
				rules.File("tests/pattern.of.yaml", conditionWithAVariableThatHasNoKindItemTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS7",
				"TS7: $nobody has no kind item",
			))
		})

		//
		// ---
		//

		const sameAsWithANameThatIsNotAVariableDefs = `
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

		const sameAsWithANameThatIsNotAVariableTestsPatternOfYaml = `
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
			            does not equal:
			              same as: member  # breaks TS7
		`

		It("rejects same as with a name that is not a variable", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, sameAsWithANameThatIsNotAVariableDefs),
				rules.File("tests/pattern.of.yaml", sameAsWithANameThatIsNotAVariableTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS7",
				"TS7: same as: names a variable alone, not \"member\"",
			))
		})

		//
		// ---
		//

		const variableOfANestedBlockUsedOutsideItDefs = `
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

		const variableOfANestedBlockUsedOutsideItTestsPatternOfYaml = `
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
			          - node: $other  # breaks TS7
			            does not equal:
			              same as: $loan
		`

		It("rejects a variable of a nested block used outside it", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, variableOfANestedBlockUsedOutsideItDefs),
				rules.File("tests/pattern.of.yaml", variableOfANestedBlockUsedOutsideItTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS7",
				"TS7: $other belongs to a nested block and is not used outside it",
			))
		})

		//
		// ---
		//

		const conditionsOnEachVariableDefs = `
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

		const conditionsOnEachVariableTestsPatternOfYaml = `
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
			          - node: $member
			            field: name
			            is set: true
			          - node: $loan
			            is a: Loan
		`

		It("accepts conditions on each variable", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, conditionsOnEachVariableDefs),
				rules.File("tests/pattern.of.yaml", conditionsOnEachVariableTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const variableOfANestedBlockUsedInsideItDefs = `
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

		const variableOfANestedBlockUsedInsideItTestsPatternOfYaml = `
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

		It("accepts a variable of a nested block used inside it", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, variableOfANestedBlockUsedInsideItDefs),
				rules.File("tests/pattern.of.yaml", variableOfANestedBlockUsedInsideItTestsPatternOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
