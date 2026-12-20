// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN2 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN2" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN2"), func() {
		const asThatIsNotAVariable = `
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

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: loan }  # breaks CN2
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
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects an as that is not a variable", func(ctx SpecContext) {
			library := rules.Defs(asThatIsNotAVariable)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN2",
				"CN2: as: must be a variable: $, a lowercase letter, then letters and digits; not \"loan\"",
			))
		})

		//
		// ---
		//

		const kindItemThatNamesALink = `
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

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: lentBook, as: $loan }  # breaks CN2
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
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a kind item that names a link", func(ctx SpecContext) {
			library := rules.Defs(kindItemThatNamesALink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN2",
				"CN2: lentBook is a Link, not a Kind",
			))
		})

		//
		// ---
		//

		const kindItemWithoutAs = `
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

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan }  # breaks CN2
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
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a kind item without as", func(ctx SpecContext) {
			library := rules.Defs(kindItemWithoutAs)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN2",
				"CN2: a kind item needs as:, unless it is in a nested block with no link items",
			))
		})

		//
		// ---
		//

		const linkItemThatNamesAKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - link: borrowedBy
			      from: $loan
			      to:   $member
			    - link: Book  # breaks CN2
			      from: $loan
			      to:   $book
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a link item that names a kind", func(ctx SpecContext) {
			library := rules.Defs(linkItemThatNamesAKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN2",
				"CN2: Book is a Kind, not a Link",
			))
		})

		//
		// ---
		//

		const linkItemWithoutTo = `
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

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - link: borrowedBy
			      from: $loan
			      to:   $member
			    - link: lentBook  # breaks CN2
			      from: $loan
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a link item without to", func(ctx SpecContext) {
			library := rules.Defs(linkItemWithoutTo)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN2",
				"CN2: a link item needs to:",
			))
		})

		//
		// ---
		//

		const matchItemThatIsNeitherAKindItemNorALinkItem = `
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

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - fact: book/dune  # breaks CN2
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
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a match item that is neither a kind item nor a link item", func(ctx SpecContext) {
			library := rules.Defs(matchItemThatIsNeitherAKindItemNorALinkItem)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN2",
				"CN2: a match item is a kind item (kind:) or a link item (link:)",
			))
		})

		//
		// ---
		//

		const linkItemWithAnInverseNameDefs = `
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
			  inverse: lentIn
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - link: borrowedBy
			      from: $loan
			      to:   $member
			    - link: lentIn
			      from: $book
			      to:   $loan
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		const linkItemWithAnInverseNameFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book

			member/ana:
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		It("accepts a link item with an inverse name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkItemWithAnInverseNameDefs),
				rules.File("docs/examples/busy-week.of.yaml", linkItemWithAnInverseNameFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const linkItemDirectlyOrIndirectly = `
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

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - link: borrowedBy
			      from: $loan
			      to:   $member
			      directly or indirectly: true
			    - link: lentBook
			      from: $loan
			      to:   $book
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts a link item with directly or indirectly", func(ctx SpecContext) {
			library := rules.Defs(linkItemDirectlyOrIndirectly)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const linkItemWithRepeated = `
			Team:
			  is: Kind
			  definition: A group of people who build and run services together.

			dependsOnTeam:
			  is: Link
			  from: Team
			  to: Team
			  reads: "{from} depends on {to}"
			  definition: The first team needs work from the second team.

			noTeamLoop:
			  is: Rule
			  type: constraint
			  says: A team must not depend on itself, directly or through other teams.
			  match:
			    - kind: { name: Team, as: $team }
			    - link: dependsOnTeam
			      from: $team
			      to:   $team
			      repeated: true  # breaks CN2
			  message: "{$team} must not depend on itself, directly or through other teams."
		`

		It("rejects repeated, and names directly or indirectly", func(ctx SpecContext) {
			library := rules.Defs(linkItemWithRepeated)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN2",
				"CN2: repeated is the old name of this key: write directly or indirectly: true",
			))
		})
	})
})
