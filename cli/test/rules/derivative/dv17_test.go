// SPDX-License-Identifier: Apache-2.0

package derivative

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DV17 in language/reference/derivative.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DV17" comment marks each line that the
// tool must report.
var _ = Describe("derivative", func() {

	Describe(rules.Rule("DV17"), func() {
		const derivativesThatWaitForEachOther = `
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

			readerIsTrusted:
			  is: Rule  # breaks DV17
			  type: derivative
			  says: A member who has borrowed nothing is a trusted member.
			  match:
			    - kind: { name: Member, as: $member }
			  filter:
			    - none:
			        match:
			          - link: hasBorrowed
			            from: $member
			            to:   Book
			  derive:
			    - node: $member
			      becomes: TrustedMember

			TrustedMember:
			  is: Kind
			  extends: Member
			  definition: A member whom the desk trusts.

			trustedMemberHasBorrowedEachBook:
			  is: Rule  # breaks DV17
			  type: derivative
			  says: A member who is not trusted has borrowed each book.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			  filter:
			    - none:
			        match:
			          - kind: { name: TrustedMember, as: $trusted }
			        filter:
			          - node: $trusted
			            equals:
			              same as: $member
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("rejects derivatives that wait for each other", func(ctx SpecContext) {
			library := rules.Defs(derivativesThatWaitForEachOther)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV17",
				"DV17: derivative readerIsTrusted depends, through none, count or is not set, on what it adds itself; it can never settle",
				"DV17: derivative trustedMemberHasBorrowedEachBook depends, through none, count or is not set, on what it adds itself; it can never settle",
			))
		})

		//
		// ---
		//

		const derivativeThatWaitsForAnother = `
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

			readerIsTrusted:
			  is: Rule
			  type: derivative
			  says: A member who has borrowed nothing is a trusted member.
			  match:
			    - kind: { name: Member, as: $member }
			  filter:
			    - none:
			        match:
			          - link: hasBorrowed
			            from: $member
			            to:   Book
			  derive:
			    - node: $member
			      becomes: TrustedMember

			TrustedMember:
			  is: Kind
			  extends: Member
			  definition: A member whom the desk trusts.
		`

		It("accepts a derivative that waits for another", func(ctx SpecContext) {
			library := rules.Defs(derivativeThatWaitsForAnother)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
