// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK9 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK9" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK9"), func() {
		const dependencyOutsideTheRangeManifest = `
			package: "@acme/library"  # breaks PK9
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.3
		`

		const dependencyOutsideTheRangeOrgDefs = `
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

		const dependencyOutsideTheRangeOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
		`

		It("rejects a dependency outside the range", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, dependencyOutsideTheRangeManifest),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", dependencyOutsideTheRangeOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", dependencyOutsideTheRangeOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK9",
				"PK9: @acme/library needs @acme/org ^1.3, but found version 1.2.0",
			))
		})

		//
		// ---
		//

		const dependencyThatIsNotThereManifest = `
			package: "@acme/library"  # breaks PK9
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/stock": ^1.0
		`

		const dependencyThatIsNotThereDefs = `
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
			  links:
			    lentBook: exactly 1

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

		const dependencyThatIsNotThereFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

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

		const dependencyThatIsNotThereTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]

			anaBorrowsDune:
			  is: Test
			  says: Ana borrows Dune, so she has borrowed it.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: member/ana
			      kind: Member
			    - name: loan/1
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    derived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }

			anaBorrowsNothing:
			  is: Test
			  says: Ana has no loan, so she has borrowed nothing. The facts of the other test do not count here.
			  facts:
			    - name: member/ana
			      kind: Member
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			  expect:
			    notDerived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }

			whoHasBorrowedDune:
			  is: Test
			  says: Ana borrows Dune, so only Ana has borrowed Dune.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: member/ana
			      kind: Member
			    - name: loan/1
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    matches:
			      - match:
			          - kind: { name: Member, as: $member }
			          - link: hasBorrowed
			            from: $member
			            to:   book/dune
			        are:
			          - $member: member/ana
		`

		It("rejects a dependency that is not there", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, dependencyThatIsNotThereManifest),
				rules.File(rules.DefsPath, dependencyThatIsNotThereDefs),
				rules.File("docs/examples/busy-week.of.yaml", dependencyThatIsNotThereFacts),
				rules.File("tests/loans.of.yaml", dependencyThatIsNotThereTests),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK9",
				"PK9: dependency @acme/stock not found in packages/, .of-lang/packages/ or ~/.of-lang/packages/",
			))
		})

		//
		// ---
		//

		const rangeOfAnUnknownFormManifest = `
			package: "@acme/library"  # breaks PK9
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ">=1.2"  # breaks PK9
		`

		const rangeOfAnUnknownFormOrgDefs = `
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

		const rangeOfAnUnknownFormOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
		`

		It("rejects a range of an unknown form", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, rangeOfAnUnknownFormManifest),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", rangeOfAnUnknownFormOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", rangeOfAnUnknownFormOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK9",
				"PK9: @acme/library needs @acme/org >=1.2, but found version 1.2.0",
				"PK9: version range \">=1.2\" must be 1.2.3, ^1.2, ^1.2.3, ~1.2 or ~1.2.3",
			))
		})

		//
		// ---
		//

		const dependencyInEachFormOfRangeManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ~1.2.0
		`

		const dependencyInEachFormOfRangeOrgDefs = `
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

		const dependencyInEachFormOfRangeOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
		`

		It("accepts a dependency in each form of range", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, dependencyInEachFormOfRangeManifest),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", dependencyInEachFormOfRangeOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", dependencyInEachFormOfRangeOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
