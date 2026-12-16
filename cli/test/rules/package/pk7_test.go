// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK7 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK7" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK7"), func() {
		const dependsonWithoutTheNamespaceManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "acme/org": ^1.2  # breaks PK7
		`

		const dependsonWithoutTheNamespaceDefs = `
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

		const dependsonWithoutTheNamespaceFacts = `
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

		const dependsonWithoutTheNamespaceTests = `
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

		const dependsonWithoutTheNamespaceOrgDefs = `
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

		const dependsonWithoutTheNamespaceOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
		`

		It("rejects dependsOn without the namespace", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, dependsonWithoutTheNamespaceManifest),
				rules.File(rules.DefsPath, dependsonWithoutTheNamespaceDefs),
				rules.File("docs/examples/busy-week.of.yaml", dependsonWithoutTheNamespaceFacts),
				rules.File("tests/loans.of.yaml", dependsonWithoutTheNamespaceTests),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", dependsonWithoutTheNamespaceOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", dependsonWithoutTheNamespaceOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK7",
				"PK7: acme/org is not a full package name",
			))
		})

		//
		// ---
		//

		const dependsonWithTheFullNameManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.2
		`

		const dependsonWithTheFullNameOrgDefs = `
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

		const dependsonWithTheFullNameOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
		`

		It("accepts dependsOn with the full name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, dependsonWithTheFullNameManifest),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", dependsonWithTheFullNameOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", dependsonWithTheFullNameOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
