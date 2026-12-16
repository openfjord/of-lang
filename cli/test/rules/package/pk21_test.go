// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK21 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK21" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK21"), func() {
		const orphanKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Shelf:
			  is: Kind  # breaks PK21
			  definition: A shelf that holds books.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a kind that nothing refers to", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(orphanKind))
			Expect(result).To(rules.BreakRule("PK21",
				"PK21: kind Shelf connects to nothing in the package: no link, union, extends, rule or action refers to it; connect it, or mark it future: true",
			))
		})

		//
		// ---
		//

		const orphanValueType = `
			Isbn:
			  is: ValueType  # breaks PK21
			  definition: The number that names one edition of a book.
			  type: string

			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    isbn:
			      type: string

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects a value type that no field uses", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(orphanValueType))
			Expect(result).To(rules.BreakRule("PK21",
				"PK21: value type Isbn connects to nothing in the package: no field refers to it; connect it, or mark it future: true",
			))
		})

		//
		// ---
		//

		const actorConnectedByItsLink = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Librarian:
			  is: Actor
			  links:
			    looksAfter: at least 1

			looksAfter:
			  is: Link
			  from: Librarian
			  to: Book
			  reads: "{from} looks after {to}"
			  definition: The librarian keeps the book in good repair.
		`

		It("accepts an actor that the link that it counts connects", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(actorConnectedByItsLink))
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const orphanDocDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.

			LendingRules:
			  is: Doc  # breaks PK21
			  path: file:../docs/lending.md
		`

		const orphanDocLending = `
			# Lending

			A member can borrow a book for three weeks.
		`

		It("rejects a doc that no kind lists and no acceptance test covers", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, orphanDocDefs),
				rules.File("docs/lending.md", orphanDocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK21",
				"PK21: doc LendingRules connects to nothing in the package: no kind, action or acceptance test refers to it; connect it, or mark it future: true",
			))
		})

		//
		// ---
		//

		const kindConnectedByALink = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Shelf:
			  is: Kind
			  definition: A shelf that holds books.

			onShelf:
			  is: Link
			  from: Book
			  to: Shelf
			  reads: "{from} is on {to}"
			  definition: The shelf that holds the book.
		`

		It("accepts kinds that only a link connects", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(kindConnectedByALink))
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const kindConnectedByExtends = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Novel:
			  is: Kind
			  extends: Book
			  definition: A book that tells a story that the author made up.
		`

		It("accepts kinds that only extends connects", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(kindConnectedByExtends))
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const valueTypeUsedByAField = `
			Isbn:
			  is: ValueType
			  definition: The number that names one edition of a book.
			  type: string

			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    isbn:
			      type: Isbn

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("accepts a value type that only a field uses", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(valueTypeUsedByAField))
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const docCoveredByAnAcceptanceTestDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md
		`

		const docCoveredByAnAcceptanceTestLending = `
			# Lending

			A member can borrow a book for three weeks.
		`

		const docCoveredByAnAcceptanceTestTests = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [{ name: LendingRules, as: Rules }]

			aLoanEndsOnTime:
			  is: AcceptanceTest
			  says: A member who returns a book on time pays nothing.
			  covers: [Rules]
			  given:
			    - a member who borrowed a book
			  when: the member returns the book on time
			  then:
			    - the member pays no fine
		`

		It("accepts a doc that only an acceptance test covers, through the name that its file imports", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docCoveredByAnAcceptanceTestDefs),
				rules.File("docs/lending.md", docCoveredByAnAcceptanceTestLending),
				rules.File("tests/acceptance/lending.of.yaml", docCoveredByAnAcceptanceTestTests),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const exportedKindManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  kinds: [Book]
		`

		const exportedKindDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
		`

		It("accepts a kind that the package exports", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportedKindManifest),
				rules.File(rules.DefsPath, exportedKindDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const futureKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.

			Shelf:
			  is: Kind
			  future: true
			  definition: A shelf that holds books.
		`

		It("accepts a future kind that nothing refers to", func(ctx SpecContext) {
			result := rules.Check(ctx, rules.Defs(futureKind))
			Expect(result).To(rules.Pass())
		})
	})
})
