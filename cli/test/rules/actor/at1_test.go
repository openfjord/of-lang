// SPDX-License-Identifier: Apache-2.0

package actor

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AT1 in language/reference/actor.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AT1" comment marks each line that the
// tool must report.
var _ = Describe("actor", func() {

	Describe(rules.Rule("AT1"), func() {
		const actorAmongTheExamplesDefs = `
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
		`

		const actorAmongTheExamplesFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Branch]

			branch/main:
			  is: Fact
			  kind: Branch

			Porter:  # breaks AT1
			  is: Actor
			  links:
			    worksAt: exactly 1
		`

		It("rejects an actor among the examples", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, actorAmongTheExamplesDefs),
				rules.File("docs/examples/busy-week.of.yaml", actorAmongTheExamplesFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("AT1",
				"FL4: Porter says is: Actor; a file of facts holds only facts",
			))
		})

		//
		// ---
		//

		const actorAmongTheDefinitions = `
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

		It("accepts an actor among the definitions", func(ctx SpecContext) {
			library := rules.Defs(actorAmongTheDefinitions)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
