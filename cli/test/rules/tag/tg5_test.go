// SPDX-License-Identifier: Apache-2.0

package tag

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TG5 in language/reference/tag.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TG5" comment marks each line that the
// tool must report.
var _ = Describe("tag", func() {

	Describe(rules.Rule("TG5"), func() {
		const taggedDerivativeThatNamesAKindWithoutTheTagManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const taggedDerivativeThatNamesAKindWithoutTheTagDefs = `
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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  tags: [lending]  # breaks TG5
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

		It("rejects a tagged derivative that names a kind without the tag", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, taggedDerivativeThatNamesAKindWithoutTheTagManifest),
				rules.File(rules.DefsPath, taggedDerivativeThatNamesAKindWithoutTheTagDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG5",
				"TG5: memberHasBorrowedBook has the tag lending and refers to Book, which does not have it",
				"TG5: memberHasBorrowedBook has the tag lending and refers to Loan, which does not have it",
				"TG5: memberHasBorrowedBook has the tag lending and refers to Member, which does not have it",
				"TG5: memberHasBorrowedBook has the tag lending and refers to borrowedBy, which does not have it",
				"TG5: memberHasBorrowedBook has the tag lending and refers to hasBorrowed, which does not have it",
				"TG5: memberHasBorrowedBook has the tag lending and refers to lentBook, which does not have it",
			))
		})

		//
		// ---
		//

		const taggedKindThatExtendsAKindWithoutTheTagManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const taggedKindThatExtendsAKindWithoutTheTagDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.
			  tags: [lending]  # breaks TG5
		`

		It("rejects a tagged kind that extends a kind without the tag", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, taggedKindThatExtendsAKindWithoutTheTagManifest),
				rules.File(rules.DefsPath, taggedKindThatExtendsAKindWithoutTheTagDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG5",
				"TG5: ReferenceBook has the tag lending and refers to Book, which does not have it",
			))
		})

		//
		// ---
		//

		const taggedKindWithACountOfALinkWithoutTheTagManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const taggedKindWithACountOfALinkWithoutTheTagDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  tags: [lending]  # breaks TG5
			  definition: One book lent to one member.
			  links:
			    lentBook: exactly 1

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		It("rejects a tagged kind with a count of a link without the tag", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, taggedKindWithACountOfALinkWithoutTheTagManifest),
				rules.File(rules.DefsPath, taggedKindWithACountOfALinkWithoutTheTagDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG5",
				"TG5: Loan has the tag lending and refers to lentBook, which does not have it",
			))
		})

		//
		// ---
		//

		const taggedKindWithAFieldOfAValueTypeWithoutTheTagManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const taggedKindWithAFieldOfAValueTypeWithoutTheTagDefs = `
			Book:
			  is: Kind
			  tags: [lending]  # breaks TG5
			  definition: A title the library holds.
			  fields:
			    title: { type: Title }

			Title:
			  is: ValueType
			  definition: The title of a book.
			  type: string

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a tagged kind with a field of a value type without the tag", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, taggedKindWithAFieldOfAValueTypeWithoutTheTagManifest),
				rules.File(rules.DefsPath, taggedKindWithAFieldOfAValueTypeWithoutTheTagDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG5",
				"TG5: Book has the tag lending and refers to Title, which does not have it",
			))
		})

		//
		// ---
		//

		const taggedLinkToAKindWithoutTheTagManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const taggedLinkToAKindWithoutTheTagDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  tags: [lending]
			  definition: One book lent to one member.
			  links:
			    lentBook: exactly 1

			lentBook:
			  is: Link
			  tags: [lending]  # breaks TG5
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		It("rejects a tagged link to a kind without the tag", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, taggedLinkToAKindWithoutTheTagManifest),
				rules.File(rules.DefsPath, taggedLinkToAKindWithoutTheTagDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG5",
				"TG5: lentBook has the tag lending and refers to Book, which does not have it",
			))
		})

		//
		// ---
		//

		const taggedLinkUnderALinkWithoutTheTagManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const taggedLinkUnderALinkWithoutTheTagDefs = `
			Book:
			  is: Kind
			  tags: [lending]
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  tags: [lending]
			  definition: A person with a library card.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			keepsBook:
			  is: Link
			  tags: [lending]  # breaks TG5
			  from: Member
			  to: Book
			  reads: "{from} keeps {to}"
			  definition: The member keeps the book.
			  under: hasBorrowed
		`

		It("rejects a tagged link under a link without the tag", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, taggedLinkUnderALinkWithoutTheTagManifest),
				rules.File(rules.DefsPath, taggedLinkUnderALinkWithoutTheTagDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG5",
				"TG5: keepsBook has the tag lending and refers to hasBorrowed, which does not have it",
			))
		})

		//
		// ---
		//

		const taggedUnionThatListsAKindWithoutTheTagManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const taggedUnionThatListsAKindWithoutTheTagDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			PartnerLibrary:
			  is: Kind
			  tags: [lending]
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
			  tags: [lending]  # breaks TG5
		`

		It("rejects a tagged union that lists a kind without the tag", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, taggedUnionThatListsAKindWithoutTheTagManifest),
				rules.File(rules.DefsPath, taggedUnionThatListsAKindWithoutTheTagDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG5",
				"TG5: Reader has the tag lending and refers to Member, which does not have it",
			))
		})

		//
		// ---
		//

		const taggedDefinitionsThatReferToTaggedDefinitionsManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const taggedDefinitionsThatReferToTaggedDefinitionsDefs = `
			Book:
			  is: Kind
			  tags: [lending]
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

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
			  tags: [lending]
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.

			hasBorrowed:
			  is: Link
			  tags: [lending]
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  tags: [lending]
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

		const taggedDefinitionsThatReferToTaggedDefinitionsFacts = `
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

		It("accepts tagged definitions that refer to tagged definitions", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, taggedDefinitionsThatReferToTaggedDefinitionsManifest),
				rules.File(rules.DefsPath, taggedDefinitionsThatReferToTaggedDefinitionsDefs),
				rules.File("docs/examples/busy-week.of.yaml", taggedDefinitionsThatReferToTaggedDefinitionsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const untaggedDefinitionThatRefersToATaggedOneManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const untaggedDefinitionThatRefersToATaggedOneDefs = `
			Book:
			  is: Kind
			  tags: [lending]
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const untaggedDefinitionThatRefersToATaggedOneFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts an untagged definition that refers to a tagged one", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, untaggedDefinitionThatRefersToATaggedOneManifest),
				rules.File(rules.DefsPath, untaggedDefinitionThatRefersToATaggedOneDefs),
				rules.File("docs/examples/busy-week.of.yaml", untaggedDefinitionThatRefersToATaggedOneFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
