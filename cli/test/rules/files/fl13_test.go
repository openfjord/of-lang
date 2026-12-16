// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL13 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL13"), func() {
		const inverseNameImportedAloneDefs = `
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

		const inverseNameImportedAloneFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, hasLoan]

			book/dune:
			  is: Fact
			  kind: Book

			member/ana:
			  is: Fact
			  kind: Member
			  links:
			    hasLoan: loan/1

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
		`

		It("accepts an inverse name imported alone", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, inverseNameImportedAloneDefs),
				rules.File("docs/examples/busy-week.of.yaml", inverseNameImportedAloneFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
