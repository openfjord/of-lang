// SPDX-License-Identifier: Apache-2.0

package tag

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TG3 in language/reference/tag.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TG3" comment marks each line that the
// tool must report.
var _ = Describe("tag", func() {

	Describe(rules.Rule("TG3"), func() {
		const tagThatTheManifestDoesNotDeclare = `
			Member:
			  is: Kind
			  tags: [lending]  # breaks TG3
			  definition: A person with a library card.

			sponsoredBy:
			  is: Link
			  from: Member
			  to: Member
			  reads: "{from} is sponsored by {to}"
			  definition: The member who vouched for this member.
		`

		It("rejects a tag that the manifest does not declare", func(ctx SpecContext) {
			library := rules.Defs(tagThatTheManifestDoesNotDeclare)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG3",
				"TG3: the tag lending is not in the tags of the manifest",
			))
		})

		//
		// ---
		//

		const tagsOnADocManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const tagsOnADocDefs = `
			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md
			  tags: [lending]  # breaks TG3
		`

		const tagsOnADocFines = `
			# Fines

			A late book costs a fine.
		`

		const tagsOnADocLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("rejects tags on a doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagsOnADocManifest),
				rules.File(rules.DefsPath, tagsOnADocDefs),
				rules.File("docs/fines.md", tagsOnADocFines),
				rules.File("docs/lending.md", tagsOnADocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG3",
				"FL2: tags is not allowed here; allowed: [is path]",
			))
		})

		//
		// ---
		//

		const tagsOnATestManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const tagsOnATestDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  definition: A person with a library card.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
		`

		const tagsOnATestTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, hasBorrowed]

			anaBorrowsNothing:
			  is: Test
			  tags: [lending]  # breaks TG3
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
		`

		It("rejects tags on a test", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagsOnATestManifest),
				rules.File(rules.DefsPath, tagsOnATestDefs),
				rules.File("tests/loans.of.yaml", tagsOnATestTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TG3",
				"FL2: tags is not allowed here; a test has is, says, facts and expect",
			))
		})

		//
		// ---
		//

		const tagsThatAreNotAListManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const tagsThatAreNotAListDefs = `
			Member:
			  is: Kind
			  tags: lending  # breaks TG3
			  definition: A person with a library card.
		`

		It("rejects tags that are not a list", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagsThatAreNotAListManifest),
				rules.File(rules.DefsPath, tagsThatAreNotAListDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG3",
				"TG3: tags is a list of tag names",
			))
		})

		//
		// ---
		//

		const tagsOnEachSortOfDefinitionManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const tagsOnEachSortOfDefinitionDefs = `
			Book:
			  is: Kind
			  tags: [lending]
			  definition: A title the library holds.
			  fields:
			    title: { type: Title }

			Member:
			  is: Kind
			  tags: [lending]
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  tags: [lending]
			  definition: One book lent to one member.
			  links:
			    lentBook: exactly 1

			lentBook:
			  is: Link
			  tags: [lending]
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

			Title:
			  is: ValueType
			  tags: [lending]
			  definition: The title of a book.
			  type: string

			loanIsForABook:
			  is: Rule
			  type: constraint
			  tags: [lending]
			  says: A loan must lend a book.
			  match:
			    - kind: { name: Loan, as: $loan }
			  filter:
			    - none:
			        match:
			          - link: lentBook
			            from: $loan
			            to:   Book
			  message: "{$loan} must lend a book."
		`

		const tagsOnEachSortOfDefinitionFacts = `
			import:
			  - from: file:../defs/library.of.yaml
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

		It("accepts tags on each sort of definition", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagsOnEachSortOfDefinitionManifest),
				rules.File(rules.DefsPath, tagsOnEachSortOfDefinitionDefs),
				rules.File("examples/busy-week.of.yaml", tagsOnEachSortOfDefinitionFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
