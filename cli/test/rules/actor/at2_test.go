// SPDX-License-Identifier: Apache-2.0

package actor

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AT2 in language/reference/actor.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AT2" comment marks each line that the
// tool must report.
var _ = Describe("actor", func() {

	Describe(rules.Rule("AT2"), func() {
		const actorWithNoLinks = `
			Branch:
			  is: Kind
			  definition: A building of the library.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentAt:
			  is: Link
			  from: Loan
			  to: Branch
			  reads: "{from} is lent at {to}"
			  definition: The branch that lent the book.

			Librarian:
			  is: Actor
			  links:
			    worksAt: exactly 1

			worksAt:
			  is: Link
			  from: Librarian
			  to: Branch
			  reads: "{from} works at {to}"
			  definition: The branch where the librarian works.

			Porter:
			  is: Actor  # breaks AT2
		`

		It("rejects an actor with no links", func(ctx SpecContext) {
			library := rules.Defs(actorWithNoLinks)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT2",
				"AT2: actor Porter needs links:, with one count or more",
			))
		})

		//
		// ---
		//

		const actorWithAnEmptyListOfLinks = `
			Branch:
			  is: Kind
			  definition: A building of the library.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentAt:
			  is: Link
			  from: Loan
			  to: Branch
			  reads: "{from} is lent at {to}"
			  definition: The branch that lent the book.

			Librarian:
			  is: Actor
			  links:
			    worksAt: exactly 1

			worksAt:
			  is: Link
			  from: Librarian
			  to: Branch
			  reads: "{from} works at {to}"
			  definition: The branch where the librarian works.

			Porter:
			  is: Actor  # breaks AT2
			  links: {}
		`

		It("rejects an actor with an empty list of links", func(ctx SpecContext) {
			library := rules.Defs(actorWithAnEmptyListOfLinks)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT2",
				"AT2: actor Porter needs links:, with one count or more",
			))
		})

		//
		// ---
		//

		const linkThatStartsAtAnotherActor = `
			Branch:
			  is: Kind
			  definition: A building of the library.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentAt:
			  is: Link
			  from: Loan
			  to: Branch
			  reads: "{from} is lent at {to}"
			  definition: The branch that lent the book.

			Librarian:
			  is: Actor
			  links:
			    worksAt: exactly 1

			worksAt:
			  is: Link
			  from: Librarian
			  to: Branch
			  reads: "{from} works at {to}"
			  definition: The branch where the librarian works.

			Porter:
			  is: Actor
			  links:
			    worksAt: exactly 1  # breaks AT2

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  actors: [Porter]
		`

		It("rejects a link that starts at another actor", func(ctx SpecContext) {
			library := rules.Defs(linkThatStartsAtAnotherActor)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT2",
				"AT2: Porter counts worksAt, which starts at Librarian, not at Porter",
			))
		})

		//
		// ---
		//

		const countThatIsNotWellFormed = `
			Branch:
			  is: Kind
			  definition: A building of the library.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentAt:
			  is: Link
			  from: Loan
			  to: Branch
			  reads: "{from} is lent at {to}"
			  definition: The branch that lent the book.

			Librarian:
			  is: Actor
			  links:
			    worksAt: one  # breaks AT2

			worksAt:
			  is: Link
			  from: Librarian
			  to: Branch
			  reads: "{from} works at {to}"
			  definition: The branch where the librarian works.
		`

		It("rejects a count that is not well formed", func(ctx SpecContext) {
			library := rules.Defs(countThatIsNotWellFormed)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT2",
				"AT2: the count of worksAt is \"one\"; a count is exactly N, at least N, at most N or none, where N is 1 or more",
			))
		})

		//
		// ---
		//

		const actorThatCountsAnInverseName = `
			Branch:
			  is: Kind
			  definition: A building of the library.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentAt:
			  is: Link
			  from: Loan
			  to: Branch
			  reads: "{from} is lent at {to}"
			  definition: The branch that lent the book.

			Librarian:
			  is: Actor
			  links:
			    worksAt: exactly 1
			    staffsDesk: at least 1

			worksAt:
			  is: Link
			  from: Librarian
			  to: Branch
			  reads: "{from} works at {to}"
			  definition: The branch where the librarian works.

			Desk:
			  is: Kind
			  definition: A counter where the library lends books.

			staffsLibrarian:
			  is: Link
			  from: Desk
			  to: Librarian
			  reads: "{from} is staffed by {to}"
			  definition: A desk where the librarian lends books.
			  inverse: staffsDesk
		`

		It("accepts an actor that counts an inverse name", func(ctx SpecContext) {
			library := rules.Defs(actorThatCountsAnInverseName)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
