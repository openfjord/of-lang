// SPDX-License-Identifier: Apache-2.0

package actor

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AT5 in language/reference/actor.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AT5" comment marks each line that the
// tool must report.
var _ = Describe("actor", func() {

	Describe(rules.Rule("AT5"), func() {
		const exportedActorManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  kinds: [Branch]
			  links: [worksAt]
			  actors: [Librarian]
		`

		const exportedActorDefs = `
			Branch:
			  is: Kind
			  definition: A building of the library.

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

		It("accepts an exported actor and a link that starts at it", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportedActorManifest),
				rules.File(rules.DefsPath, exportedActorDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const actorFromAnotherPackageManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const actorFromAnotherPackageDefs = `
			import:
			  - from: pkg:@acme/org
			    use: [Clerk]  # breaks AT5

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  actors: [Clerk]
		`

		const actorFromAnotherPackageOrgDefs = `
			Team:
			  is: Kind
			  definition: A group of people who work together.

			Clerk:
			  is: Actor
			  links:
			    memberOfTeam: exactly 1

			memberOfTeam:
			  is: Link
			  from: Clerk
			  to: Team
			  reads: "{from} is a member of {to}"
			  definition: The team that the clerk works in.
		`

		const actorFromAnotherPackageOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			exports:
			  kinds: [Team]
		`

		It("rejects an actor that another package does not export", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, actorFromAnotherPackageManifest),
				rules.File(rules.DefsPath, actorFromAnotherPackageDefs),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", actorFromAnotherPackageOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", actorFromAnotherPackageOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AT5",
				"FL11: Clerk is not exported by package @acme/org",
			))
		})

		//
		// ---
		//

		const exportedActorFromAnotherPackageDefs = `
			import:
			  - from: pkg:@acme/org
			    use: [Clerk]

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  actors: [Clerk]
		`

		const exportedActorFromAnotherPackageOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			exports:
			  kinds: [Team]
			  links: [memberOfTeam]
			  actors: [Clerk]
		`

		It("accepts an actor that another package exports", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, actorFromAnotherPackageManifest),
				rules.File(rules.DefsPath, exportedActorFromAnotherPackageDefs),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", actorFromAnotherPackageOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", exportedActorFromAnotherPackageOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const actorFromAnotherFileOfThePackageDefs = `
			Branch:
			  is: Kind
			  definition: A building of the library.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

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

		const actorFromAnotherFileOfThePackageActions = `
			import:
			  - from: file:library.of.yaml
			    use: [Loan, Librarian]

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  actors: [Librarian]
		`

		It("accepts an actor from another file of the package", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, actorFromAnotherFileOfThePackageDefs),
				rules.File("defs/actions.of.yaml", actorFromAnotherFileOfThePackageActions),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
