// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL11 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL11" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL11"), func() {
		const nameThatThePackageDoesNotExportManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const nameThatThePackageDoesNotExportDefs = `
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
		`

		const nameThatThePackageDoesNotExportFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]
			  - from: pkg:@acme/org
			    use: [Team]  # breaks FL11

			team/desk:
			  is: Fact
			  kind: Team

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

		const nameThatThePackageDoesNotExportOrgDefs = `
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

		const nameThatThePackageDoesNotExportOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
		`

		It("rejects a name that the package does not export", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, nameThatThePackageDoesNotExportManifest),
				rules.File(rules.DefsPath, nameThatThePackageDoesNotExportDefs),
				rules.File("docs/examples/busy-week.of.yaml", nameThatThePackageDoesNotExportFacts),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", nameThatThePackageDoesNotExportOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", nameThatThePackageDoesNotExportOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL11",
				"FL11: Team is not exported by package @acme/org",
			))
		})

		//
		// ---
		//

		const packageThatIsNotInDependsonDefs = `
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
		`

		const packageThatIsNotInDependsonFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]
			  - from: pkg:@acme/org  # breaks FL11
			    use: [Team]

			team/desk:
			  is: Fact
			  kind: Team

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

		const packageThatIsNotInDependsonOrgDefs = `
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

		const packageThatIsNotInDependsonOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
		`

		It("rejects a package that is not in dependsOn", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, packageThatIsNotInDependsonDefs),
				rules.File("docs/examples/busy-week.of.yaml", packageThatIsNotInDependsonFacts),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", packageThatIsNotInDependsonOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", packageThatIsNotInDependsonOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL11",
				"FL11: package @acme/org is not in dependsOn",
			))
		})

		//
		// ---
		//

		const nameThatThePackageExportsManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const nameThatThePackageExportsFacts = `
			import:
			  - from: pkg:@acme/org
			    use: [Team]

			team/desk:
			  is: Fact
			  kind: Team
		`

		const nameThatThePackageExportsOrgDefs = `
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

		const nameThatThePackageExportsOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			exports:
			  kinds: [Team]
		`

		It("accepts a name that the package exports", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, nameThatThePackageExportsManifest),
				rules.File("docs/examples/busy-week.of.yaml", nameThatThePackageExportsFacts),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", nameThatThePackageExportsOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", nameThatThePackageExportsOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
