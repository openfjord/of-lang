// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK13 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK13" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK13"), func() {
		const extensionPointWithBothKeysManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			openFor:
			  - extend: Book  # breaks PK13
			    under: lentBook
		`

		It("rejects an extension point with both keys", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, extensionPointWithBothKeysManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK13",
				"PK13: an extension point is either extend: a kind or under: a link",
			))
		})

		//
		// ---
		//

		const openforExtendOfANameThatIsNotAKindManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			openFor:
			  - extend: lentBook  # breaks PK13
		`

		It("rejects openFor extend of a name that is not a kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, openforExtendOfANameThatIsNotAKindManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK13",
				"PK13: openFor: extend names lentBook, which is not a kind of the package",
			))
		})

		//
		// ---
		//

		const openforExtendOfAUnionManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			openFor:
			  - extend: Reader  # breaks PK13
		`

		const openforExtendOfAUnionDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
		`

		It("rejects openFor extend of a union", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, openforExtendOfAUnionManifest),
				rules.File(rules.DefsPath, openforExtendOfAUnionDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK13",
				"PK13: openFor: extend names Reader, which is a union; no kind extends a union",
			))
		})

		//
		// ---
		//

		const openforUnderOfANameThatIsNotALinkManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			openFor:
			  - under: Book  # breaks PK13
		`

		It("rejects openFor under of a name that is not a link", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, openforUnderOfANameThatIsNotALinkManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK13",
				"PK13: openFor: under names Book, which is not a link of the package",
			))
		})

		//
		// ---
		//

		const openforOfAKindAndALinkManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			openFor:
			  - extend: Book
			  - under: lentBook
		`

		const openforOfAKindAndALinkDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		It("accepts openFor of a kind and a link", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, openforOfAKindAndALinkManifest),
				rules.File(rules.DefsPath, openforOfAKindAndALinkDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
