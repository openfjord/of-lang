// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC9 in language/reference/package.md.
// Each It() runs of-lang on the files in the constants just above it.
// A heading that gives no name defines nothing, so the tool reports the
// import of its name under FL10.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC9"), func() {
		const namesOfSectionsDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules, LoanPeriods, LateReturns, MembersCard, Fines, ReadingRooms, API2Keys]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules, API2Keys]

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  docs: [LoanPeriods, LateReturns, Fines]

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			Librarian:
			  is: Actor
			  links:
			    worksAtDesk: exactly 1

			worksAtDesk:
			  is: Link
			  from: Librarian
			  to: Desk
			  reads: "{from} works at {to}"
			  definition: The desk where the librarian lends books.

			Desk:
			  is: Kind
			  definition: A counter where the library lends books.
			  docs: [ReadingRooms]

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
			  actors: [Librarian]
			  docs: [MembersCard]
		`

		const namesOfSectionsLending = `
			# Lending Policy

			## Lending Rules

			## Loan Periods

			A member keeps a book for three weeks.

			### Overdue Loans

			## Late Returns

			A member who returns a book late pays a fine.

			## *Members* ` + "`Card`" + `

			## Fines  <!-- a comment is not part of the heading -->

			## API2 Keys

			## Why the library lends books

			Reading Rooms
			-------------
		`

		It("accepts the names of ## headings in Title Case", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, namesOfSectionsDefs),
				rules.File("defs/lending.of.md", namesOfSectionsLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const headingsThatGiveNoNameDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules, LendingPolicy, LateReturns, OverdueLoans, TheMembersCard, FinesAndFees]  # breaks FL10

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const headingsThatGiveNoNameLending = `
			# Lending Policy

			## Lending Rules

			## Late returns

			### Overdue Loans

			## The Member's Card

			## Fines & Fees

			## Late  Returns
		`

		It("rejects the name of a heading that is not ## or not in Title Case", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, headingsThatGiveNoNameDefs),
				rules.File("defs/lending.of.md", headingsThatGiveNoNameLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL10",
				"FL10: LendingPolicy is not defined in file:lending.of.md",
				"FL10: LateReturns is not defined in file:lending.of.md",
				"FL10: OverdueLoans is not defined in file:lending.of.md",
				"FL10: TheMembersCard is not defined in file:lending.of.md",
				"FL10: FinesAndFees is not defined in file:lending.of.md",
			))
		})
		//
		// ---
		//

		const sameNameInOneDocDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const sameNameInOneDocLending = `
			## Lending Rules

			## Late Returns

			## Late Returns  <!-- breaks DC9 -->
		`

		It("rejects two sections of one doc with the same name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, sameNameInOneDocDefs),
				rules.File("defs/lending.of.md", sameNameInOneDocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC9",
				"DC9: LateReturns is already the name of a section of this doc, at line 3",
			))
		})

		//
		// ---
		//

		const sameNameInTwoDocsDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules, { name: Overview, as: LendingOverview }]
			  - from: file:fines.of.md
			    use: [{ name: Overview, as: FinesOverview }]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules, LendingOverview, FinesOverview]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const sameNameInTwoDocsLending = `
			## Overview

			## Lending Rules

			## Book

			## Sequel Of
		`

		const sameNameInTwoDocsFines = `
			## Overview

			A late book costs a fine.
		`

		It("accepts the same name in two docs, and the name of a definition", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, sameNameInTwoDocsDefs),
				rules.File("defs/lending.of.md", sameNameInTwoDocsLending),
				rules.File("defs/fines.of.md", sameNameInTwoDocsFines),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
