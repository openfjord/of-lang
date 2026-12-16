// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK10 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK10" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK10"), func() {
		const packagesThatDependOnEachOtherManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const packagesThatDependOnEachOtherDefs = `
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

		const packagesThatDependOnEachOtherFacts = `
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

		const packagesThatDependOnEachOtherTests = `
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

		const packagesThatDependOnEachOtherOrgDefs = `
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

		const packagesThatDependOnEachOtherOrgManifest = `
			package: "@acme/org"  # breaks PK10
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			dependsOn:
			  "@acme/library": ^0.1
		`

		It("rejects packages that depend on each other", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, packagesThatDependOnEachOtherManifest),
				rules.File(rules.DefsPath, packagesThatDependOnEachOtherDefs),
				rules.File("docs/examples/busy-week.of.yaml", packagesThatDependOnEachOtherFacts),
				rules.File("tests/loans.of.yaml", packagesThatDependOnEachOtherTests),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", packagesThatDependOnEachOtherOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", packagesThatDependOnEachOtherOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK10",
				"PK10: packages depend on each other in a circle through @acme/library",
			))
		})

		//
		// ---
		//

		const dependencyThatDependsOnAThirdPackageManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const dependencyThatDependsOnAThirdPackageOrgDefs = `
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

		const dependencyThatDependsOnAThirdPackageOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			dependsOn:
			  "@acme/people": 1.0.0
		`

		const dependencyThatDependsOnAThirdPackagePeopleManifest = `
			package: "@acme/people"
			version: 1.0.0
			authors:
			  - People team
			rdfNamespace: people
		`

		It("accepts a dependency that depends on a third package", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, dependencyThatDependsOnAThirdPackageManifest),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", dependencyThatDependsOnAThirdPackageOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", dependencyThatDependsOnAThirdPackageOrgManifest),
				rules.File(".of-lang/packages/@acme/people/package.of.yaml", dependencyThatDependsOnAThirdPackagePeopleManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
