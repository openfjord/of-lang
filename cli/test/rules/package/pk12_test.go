// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK12 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK12" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK12"), func() {
		const derivativeThatAddsALinkOfAnotherPackageManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const derivativeThatAddsALinkOfAnotherPackageDefs = `
			import:
			  - from: pkg:@acme/org
			    use: [Team, memberOfTeam]

			teamIsPartOfItself:
			  is: Rule
			  type: derivative
			  says: Each team is part of itself.
			  match:
			    - kind: { name: Team, as: $team }
			  derive:
			    - link: memberOfTeam  # breaks PK12
			      from: $team
			      to:   $team
		`

		const derivativeThatAddsALinkOfAnotherPackageOrgDefs = `
			Team:
			  is: Kind
			  definition: A group of people who work together.

			memberOfTeam:
			  is: Link
			  from: Team
			  to: Team
			  reads: "{from} is part of {to}"
			  definition: The smaller team is part of the larger team.
		`

		const derivativeThatAddsALinkOfAnotherPackageOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			exports:
			  kinds: [Team]
			  links: [memberOfTeam]
		`

		It("rejects a derivative that adds a link of another package", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, derivativeThatAddsALinkOfAnotherPackageManifest),
				rules.File(rules.DefsPath, derivativeThatAddsALinkOfAnotherPackageDefs),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", derivativeThatAddsALinkOfAnotherPackageOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", derivativeThatAddsALinkOfAnotherPackageOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK12",
				"PK12: memberOfTeam is a link of package @acme/org; a derivative adds only links of its own package",
			))
		})

		//
		// ---
		//

		const kindThatExtendsAKindThatIsNotOpenManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const kindThatExtendsAKindThatIsNotOpenDefs = `
			import:
			  - from: pkg:@acme/org
			    use: [Team]

			Squad:
			  is: Kind  # breaks PK12
			  extends: Team
			  definition: A small team.
		`

		const kindThatExtendsAKindThatIsNotOpenOrgDefs = `
			Team:
			  is: Kind
			  definition: A group of people who work together.

			memberOfTeam:
			  is: Link
			  from: Team
			  to: Team
			  reads: "{from} is part of {to}"
			  definition: The smaller team is part of the larger team.
		`

		const kindThatExtendsAKindThatIsNotOpenOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			exports:
			  kinds: [Team]
		`

		It("rejects a kind that extends a kind that is not open", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, kindThatExtendsAKindThatIsNotOpenManifest),
				rules.File(rules.DefsPath, kindThatExtendsAKindThatIsNotOpenDefs),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", kindThatExtendsAKindThatIsNotOpenOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", kindThatExtendsAKindThatIsNotOpenOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK12",
				"PK12: Squad extends Team, which package @acme/org does not open with openFor: extend",
			))
		})

		//
		// ---
		//

		const linkUnderALinkThatIsNotOpenManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const linkUnderALinkThatIsNotOpenDefs = `
			import:
			  - from: pkg:@acme/org
			    use: [Team, memberOfTeam]

			partOfSquad:
			  is: Link  # breaks PK12
			  from: Team
			  to: Team
			  reads: "{from} is a squad of {to}"
			  definition: The squad is a part of the team.
			  under: memberOfTeam
		`

		const linkUnderALinkThatIsNotOpenOrgDefs = `
			Team:
			  is: Kind
			  definition: A group of people who work together.

			memberOfTeam:
			  is: Link
			  from: Team
			  to: Team
			  reads: "{from} is part of {to}"
			  definition: The smaller team is part of the larger team.
		`

		const linkUnderALinkThatIsNotOpenOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			exports:
			  kinds: [Team]
			  links: [memberOfTeam]
		`

		It("rejects a link under a link that is not open", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, linkUnderALinkThatIsNotOpenManifest),
				rules.File(rules.DefsPath, linkUnderALinkThatIsNotOpenDefs),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", linkUnderALinkThatIsNotOpenOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", linkUnderALinkThatIsNotOpenOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK12",
				"PK12: partOfSquad is under memberOfTeam, which package @acme/org does not open with openFor: under",
			))
		})

		//
		// ---
		//

		const kindThatExtendsAKindThatIsOpenAndALinkToItManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const kindThatExtendsAKindThatIsOpenAndALinkToItDefs = `
			import:
			  - from: pkg:@acme/org
			    use: [Team]

			Member:
			  is: Kind
			  definition: A person with a library card.

			Squad:
			  is: Kind
			  extends: Team
			  definition: A small team.

			runsDesk:
			  is: Link
			  from: Member
			  to: Team
			  reads: "{from} runs the desk of {to}"
			  definition: The member runs the lending desk for the team.
		`

		const kindThatExtendsAKindThatIsOpenAndALinkToItOrgDefs = `
			Team:
			  is: Kind
			  definition: A group of people who work together.

			memberOfTeam:
			  is: Link
			  from: Team
			  to: Team
			  reads: "{from} is part of {to}"
			  definition: The smaller team is part of the larger team.
		`

		const kindThatExtendsAKindThatIsOpenAndALinkToItOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			exports:
			  kinds: [Team]
			openFor:
			  - extend: Team
		`

		It("accepts a kind that extends a kind that is open and a link to it", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, kindThatExtendsAKindThatIsOpenAndALinkToItManifest),
				rules.File(rules.DefsPath, kindThatExtendsAKindThatIsOpenAndALinkToItDefs),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", kindThatExtendsAKindThatIsOpenAndALinkToItOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", kindThatExtendsAKindThatIsOpenAndALinkToItOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
