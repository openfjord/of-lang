// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD11 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD11" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD11"), func() {
		const memberThatDerivativesMakeTwoListedKindsDefs = `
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

			VipMember:
			  is: Kind
			  extends: Member
			  definition: A member who gets new books first.

			HonoraryMember:
			  is: Kind
			  extends: Member
			  definition: A member whom the library honors.

			Badge:
			  is: Kind
			  definition: The one mark of a member that the desk shows.
			  oneOf: [VipMember, HonoraryMember]

			everyMemberIsVip:
			  is: Rule
			  type: derivative
			  says: Each member gets new books first.
			  match:
			    - kind: { name: Member, as: $member }
			  derive:
			    - node: $member
			      becomes: VipMember

			everyMemberIsHonorary:
			  is: Rule
			  type: derivative
			  says: The library honors each member.
			  match:
			    - kind: { name: Member, as: $member }
			  derive:
			    - node: $member
			      becomes: HonoraryMember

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

		const memberThatDerivativesMakeTwoListedKindsFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

			member/ana:  # breaks KD11
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		It("rejects a member that derivatives make two listed kinds", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, memberThatDerivativesMakeTwoListedKindsDefs),
				rules.File("docs/examples/busy-week.of.yaml", memberThatDerivativesMakeTwoListedKindsFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("KD11",
				"KD11: member/ana is a Badge, so it must be exactly one of its kinds, but it is VipMember and HonoraryMember",
			))
		})

		//
		// ---
		//

		const memberThatADerivativeMakesOneListedKindDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			VipMember:
			  is: Kind
			  extends: Member
			  definition: A member who gets new books first.

			HonoraryMember:
			  is: Kind
			  extends: Member
			  definition: A member whom the library honors.

			Badge:
			  is: Kind
			  definition: The one mark of a member that the desk shows.
			  oneOf: [VipMember, HonoraryMember]

			everyMemberIsVip:
			  is: Rule
			  type: derivative
			  says: Each member gets new books first.
			  match:
			    - kind: { name: Member, as: $member }
			  derive:
			    - node: $member
			      becomes: VipMember
		`

		const memberThatADerivativeMakesOneListedKindFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts a member that a derivative makes one listed kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, memberThatADerivativeMakesOneListedKindDefs),
				rules.File("docs/examples/busy-week.of.yaml", memberThatADerivativeMakesOneListedKindFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.Pass())
		})
	})
})
