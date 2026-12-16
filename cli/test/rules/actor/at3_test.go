// SPDX-License-Identifier: Apache-2.0

package actor

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AT3 in language/reference/actor.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AT3" comment marks each line that the
// tool must report.
var _ = Describe("actor", func() {

	Describe(rules.Rule("AT3"), func() {
		const kindThatExtendsAnActor = `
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

			HeadLibrarian:
			  is: Kind
			  definition: The librarian who runs a branch.
			  extends: Librarian  # breaks AT3
		`

		It("rejects a kind that extends an actor", func(ctx SpecContext) {
			library := rules.Defs(kindThatExtendsAnActor)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT3",
				"AT3: Librarian is an actor, not a kind",
			))
		})

		//
		// ---
		//

		const unionThatListsAnActor = `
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

			Staff:
			  is: Kind
			  definition: Anyone who works at a branch.
			  oneOf: [Branch, Librarian]  # breaks AT3
		`

		It("rejects a union that lists an actor", func(ctx SpecContext) {
			library := rules.Defs(unionThatListsAnActor)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT3",
				"AT3: Librarian is an actor, not a kind",
			))
		})

		//
		// ---
		//

		const actionThatTargetsAnActor = `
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

			moveLibrarian:
			  is: Action
			  definition: Sends a librarian to a different branch.
			  target: Librarian  # breaks AT3
			  actors: [Librarian]
		`

		It("rejects an action that targets an actor", func(ctx SpecContext) {
			library := rules.Defs(actionThatTargetsAnActor)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT3",
				"AT3: Librarian is an actor, not a kind",
			))
		})

		//
		// ---
		//

		const ruleThatMatchesAnActor = `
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

			everyLibrarianWorks:
			  is: Rule
			  type: constraint
			  says: Each librarian works at a branch.
			  match:
			    - kind: { name: Librarian, as: $librarian }  # breaks AT3
			  message: "{$librarian} works nowhere."
		`

		It("rejects a rule that matches an actor", func(ctx SpecContext) {
			library := rules.Defs(ruleThatMatchesAnActor)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT3",
				"AT3: Librarian is an actor, not a kind",
			))
		})

		//
		// ---
		//

		const factOfAnActorDefs = `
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

		const factOfAnActorFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Librarian]

			librarian/ana:  # breaks AT3
			  is: Fact
			  kind: Librarian
		`

		It("rejects a fact of an actor", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factOfAnActorDefs),
				rules.File("docs/examples/busy-week.of.yaml", factOfAnActorFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("AT3",
				"AT3: Librarian is an actor, not a kind",
			))
		})

		//
		// ---
		//

		const linkFromAnActorToAKind = `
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

		It("accepts a link from an actor to a kind", func(ctx SpecContext) {
			library := rules.Defs(linkFromAnActorToAKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
