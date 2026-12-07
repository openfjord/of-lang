// SPDX-License-Identifier: Apache-2.0

package link

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule LK4 in language/reference/link.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks LK4" comment marks each line that the
// tool must report.
var _ = Describe("link", func() {

	Describe(rules.Rule("LK4"), func() {
		const linkUnderALinkWithOtherEnds = `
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
			  is: Link  # breaks LK4
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
			  under: borrowedBy

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		It("rejects a link under a link with other ends", func(ctx SpecContext) {
			library := rules.Defs(linkUnderALinkWithOtherEnds)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK4",
				"LK4: lentBook joins Loan to Book, which does not fit under borrowedBy, which joins Loan to Member",
			))
		})

		//
		// ---
		//

		const linkUnderAnInverseName = `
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
			  inverse: hasLoan
			  definition: The member who took the book home.

			holdsLoan:
			  is: Link
			  from: Member
			  to: Loan
			  reads: "{from} holds {to}"
			  definition: The member has the loan.
			  under: hasLoan  # breaks LK4
		`

		It("rejects a link under an inverse name", func(ctx SpecContext) {
			library := rules.Defs(linkUnderAnInverseName)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK4",
				"LK4: hasLoan is an inverse name; under: names a declared link",
			))
		})

		//
		// ---
		//

		const linkUnderItself = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			holdsBook:
			  is: Link  # breaks LK4
			  from: Member
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The member holds the book.
			  under: holdsBook
		`

		It("rejects a link under itself", func(ctx SpecContext) {
			library := rules.Defs(linkUnderItself)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK4",
				"LK4: holdsBook is under itself through holdsBook",
			))
		})

		//
		// ---
		//

		const linkUnderItselfThroughAnotherLink = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			keepsBook:
			  is: Link  # breaks LK4
			  from: Member
			  to: Book
			  reads: "{from} keeps {to}"
			  definition: The member keeps the book.
			  under: holdsBook

			holdsBook:
			  is: Link  # breaks LK4
			  from: Member
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The member holds the book.
			  under: keepsBook
		`

		It("rejects a link under itself through another link", func(ctx SpecContext) {
			library := rules.Defs(linkUnderItselfThroughAnotherLink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK4",
				"LK4: keepsBook is under itself through holdsBook",
				"LK4: holdsBook is under itself through keepsBook",
			))
		})

		//
		// ---
		//

		const linkUnderALinkFromANarrowerKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			PremiumMember:
			  is: Kind
			  extends: Member
			  definition: A member who pays.

			keepsBook:
			  is: Link
			  from: PremiumMember
			  to: Book
			  reads: "{from} keeps {to}"
			  definition: The member keeps the book for a long time.
			  under: hasBorrowed
		`

		It("accepts a link under a link from a narrower kind", func(ctx SpecContext) {
			library := rules.Defs(linkUnderALinkFromANarrowerKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
