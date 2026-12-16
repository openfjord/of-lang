// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL6 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL6" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL6"), func() {
		const inverseNameThatIsALink = `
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
			  inverse: hasBorrowed
			  definition: The member who took the book home.

			hasBorrowed:  # breaks FL6
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
		`

		It("rejects an inverse name that is a link", func(ctx SpecContext) {
			library := rules.Defs(inverseNameThatIsALink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL6",
				"FL6: hasBorrowed is already defined at defs/library.of.yaml:24:1",
			))
		})

		//
		// ---
		//

		const namesInTwoFilesDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
		`

		const namesInTwoFilesDefsMoreOfYaml = `
			Book:  # breaks FL6
			  is: Kind
			  definition: A book.
		`

		It("rejects names in two files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, namesInTwoFilesDefs),
				rules.File("defs/more.of.yaml", namesInTwoFilesDefsMoreOfYaml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL6",
				"FL6: Book is already defined at defs/library.of.yaml:1:1",
			))
		})

		//
		// ---
		//

		const namesThatDifferOnlyByCase = `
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

			hasborrowed:  # breaks FL6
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

		It("rejects names that differ only by case", func(ctx SpecContext) {
			library := rules.Defs(namesThatDifferOnlyByCase)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL6",
				"FL6: hasborrowed differs from hasBorrowed, defined at defs/library.of.yaml:31:1, only by case",
			))
		})

		//
		// ---
		//

		const inverseNameOfItsOwnDefs = `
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
			  inverse: hasLoan
			  definition: The member who took the book home.
		`

		const inverseNameOfItsOwnFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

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

		It("accepts an inverse name of its own", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, inverseNameOfItsOwnDefs),
				rules.File("docs/examples/busy-week.of.yaml", inverseNameOfItsOwnFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
