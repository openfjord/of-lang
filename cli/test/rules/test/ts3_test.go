// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TS3 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TS3" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS3"), func() {
		const derivedThatNamesALinkTheFileDoesNotImportDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  definition: A person with a library card.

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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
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
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		const derivedThatNamesALinkTheFileDoesNotImportTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			anaBorrowsDune:
			  is: Test
			  says: Ana borrows Dune, so she has borrowed it.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: member/ana
			      kind: Member
			    - name: loan/1
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    derived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }  # breaks TS3

			anaBorrowsNothing:
			  is: Test
			  says: Ana has no loan, so she has borrowed nothing. The facts of the other test do not count here.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			  expect:
			    notDerived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }  # breaks TS3

			whoHasBorrowedDune:
			  is: Test
			  says: Ana borrows Dune, so only Ana has borrowed Dune.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: member/ana
			      kind: Member
			    - name: loan/1
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    matches:
			      - match:
			          - kind: { name: Member, as: $member }
			          - link: lentBook
			            from: Loan
			            to:   book/dune
			          - link: borrowedBy
			            from: Loan
			            to:   $member
			        are:
			          - $member: member/ana
		`

		It("rejects a derived that names a link the file does not import", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, derivedThatNamesALinkTheFileDoesNotImportDefs),
				rules.File("tests/loans.of.yaml", derivedThatNamesALinkTheFileDoesNotImportTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS3",
				"FL9: hasBorrowed is not defined in this file or imported",
				"FL9: hasBorrowed is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const rejectedThatNamesADerivativeDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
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
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		const rejectedThatNamesADerivativeTestsRejectedOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Member, memberHasBorrowedBook]

			anaIsAMember:
			  is: Test
			  says: Ana is a member.
			  facts:
			    - name: member/ana
			      kind: Member
			  expect:
			    rejected: [memberHasBorrowedBook]  # breaks TS3
		`

		It("rejects a rejected that names a derivative", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, rejectedThatNamesADerivativeDefs),
				rules.File("tests/rejected.of.yaml", rejectedThatNamesADerivativeTestsRejectedOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS3",
				"TS3: memberHasBorrowedBook is a derivative rule; rejected names constraint rules and counts",
			))
		})

		//
		// ---
		//

		const rejectedThatNamesAKindDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			sponsoredBy:
			  is: Link
			  from: Member
			  to: Member
			  reads: "{from} is sponsored by {to}"
			  definition: The member who vouched for this member.
		`

		const rejectedThatNamesAKindTestsRejectedOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Member]

			anaIsAMember:
			  is: Test
			  says: Ana is a member.
			  facts:
			    - name: member/ana
			      kind: Member
			  expect:
			    rejected: [Member]  # breaks TS3
		`

		It("rejects a rejected that names a kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, rejectedThatNamesAKindDefs),
				rules.File("tests/rejected.of.yaml", rejectedThatNamesAKindTestsRejectedOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS3",
				"TS3: Member is a Kind, not a Rule",
			))
		})

		//
		// ---
		//

		const rejectedThatNamesAConstraintDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			atLeastOneBook:
			  is: Rule
			  type: constraint
			  says: The library must hold one book or more.
			  filter:
			    - count:
			        match:
			          - kind: { name: Book }
			      is below:
			        value: 1
			  message: The library must hold one book or more.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
		`

		const rejectedThatNamesAConstraintTestsRejectedOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Member, atLeastOneBook]

			anaIsAMember:
			  is: Test
			  says: Ana is a member, and the library has no book.
			  facts:
			    - name: member/ana
			      kind: Member
			  expect:
			    rejected: [atLeastOneBook]
		`

		It("accepts a rejected that names a constraint", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, rejectedThatNamesAConstraintDefs),
				rules.File("tests/rejected.of.yaml", rejectedThatNamesAConstraintTestsRejectedOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
