// SPDX-License-Identifier: Apache-2.0

package actor

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AT4 in language/reference/actor.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AT4" comment marks each line that the
// tool must report.
var _ = Describe("actor", func() {

	Describe(rules.Rule("AT4"), func() {
		const factWithALinkToAnActorDefs = `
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
			  inverse: employsLibrarian
		`

		const factWithALinkToAnActorFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Branch, employsLibrarian]

			branch/main:
			  is: Fact
			  kind: Branch
			  links:
			    employsLibrarian: librarian/ana  # breaks AT4
		`

		It("rejects a fact with a link to an actor", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factWithALinkToAnActorDefs),
				rules.File("docs/examples/busy-week.of.yaml", factWithALinkToAnActorFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("AT4",
				"AT4: employsLibrarian starts or ends at an actor, and no fact links to an actor",
			))
		})

		//
		// ---
		//

		const ruleWithALinkToAnActor = `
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

			Desk:
			  is: Kind
			  definition: A counter where the library lends books.

			deskIn:
			  is: Link
			  from: Desk
			  to: Branch
			  reads: "{from} is in {to}"
			  definition: The branch that has the desk.

			branchHasADesk:
			  is: Rule
			  type: constraint
			  says: Each branch has a librarian.
			  match:
			    - kind: { name: Branch, as: $branch }
			    - link: worksAt  # breaks AT4
			      from: $branch
			      to: $branch
			  message: "{$branch} has no librarian."
		`

		It("rejects a rule with a link to an actor", func(ctx SpecContext) {
			library := rules.Defs(ruleWithALinkToAnActor)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT4",
				"AT4: worksAt starts or ends at an actor, and no fact links to an actor",
			))
		})

		//
		// ---
		//

		const kindThatCountsALinkToAnActor = `
			Branch:
			  is: Kind
			  definition: A building of the library.
			  links:
			    employsLibrarian: at least 1  # breaks AT4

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
			  inverse: employsLibrarian
		`

		It("rejects a kind that counts a link to an actor", func(ctx SpecContext) {
			library := rules.Defs(kindThatCountsALinkToAnActor)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT4",
				"AT4: Branch counts employsLibrarian, which starts or ends at an actor, and no fact links to an actor",
			))
		})

		//
		// ---
		//

		const actorThatCountsItsLink = `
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
		`

		It("accepts an actor that counts its link", func(ctx SpecContext) {
			library := rules.Defs(actorThatCountsItsLink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
