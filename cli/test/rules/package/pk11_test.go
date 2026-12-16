// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK11 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK11" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK11"), func() {
		const exportOfAnInverseNameManifest = `
			package: "@acme/library"  # breaks PK11
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  links: [hasLoan]
		`

		const exportOfAnInverseNameDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  inverse: hasLoan
			  definition: The member who took the book home.
		`

		It("rejects an export of an inverse name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportOfAnInverseNameManifest),
				rules.File(rules.DefsPath, exportOfAnInverseNameDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK11",
				"PK11: exports hasLoan, an inverse name; export its link borrowedBy, which exports both",
			))
		})

		//
		// ---
		//

		const exportOfTheWrongSortManifest = `
			package: "@acme/library"  # breaks PK11
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  links: [Book]
		`

		const exportOfTheWrongSortDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects an export of the wrong sort", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportOfTheWrongSortManifest),
				rules.File(rules.DefsPath, exportOfTheWrongSortDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK11",
				"PK11: exports Book as a Link, but it is a Kind",
			))
		})

		//
		// ---
		//

		const exportThatThePackageDoesNotDefineManifest = `
			package: "@acme/library"  # breaks PK11
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  kinds: [Shelf]
		`

		It("rejects an export that the package does not define", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportThatThePackageDoesNotDefineManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK11",
				"PK11: exports Shelf, which the package does not define",
			))
		})

		//
		// ---
		//

		const exportsOfEachSortManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  kinds: [Book, Member]
			  links: [lentBook]
			  valueTypes: [Title]
		`

		const exportsOfEachSortDefs = `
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

			Title:
			  is: ValueType
			  definition: The title of a book.
			  type: string
		`

		It("accepts exports of each sort", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportsOfEachSortManifest),
				rules.File(rules.DefsPath, exportsOfEachSortDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
