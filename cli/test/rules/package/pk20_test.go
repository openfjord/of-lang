// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK20 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK20"), func() {
		const coreManifest = `
			package: "@acme/core"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: core
			exports:
			  kinds: [Member]
		`

		const coreDefs = `
			Member:
			  is: Kind
			  definition: A person who may borrow from the library.
		`

		const embeddedButNotDependedOnManifest = `
			package: "@acme/library"  # breaks PK20
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects an embedded package that dependsOn does not name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, embeddedButNotDependedOnManifest),
				rules.File("packages/core/package.of.yaml", coreManifest),
				rules.File("packages/core/defs/core.of.yaml", coreDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK20",
				"PK20: the package embeds @acme/core in packages/core, but dependsOn does not name it",
			))
		})

		//
		// ---
		//

		const folderWithAnotherNameManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/core": ^0.1
		`

		It("rejects a folder that does not have the last part of the package's name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, folderWithAnotherNameManifest),
				rules.File("packages/core/package.of.yaml", coreManifest),
				rules.File("packages/core/defs/core.of.yaml", coreDefs),
				rules.File("packages/base/package.of.yaml", coreManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK20",
				"PK20: packages/base holds @acme/core; its folder has the last part of its name",
			))
		})

		//
		// ---
		//

		const metaManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/core": ^0.1
			  "@acme/lending": ^0.1
		`

		const lendingManifest = `
			package: "@acme/lending"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: lending
			dependsOn:
			  "@acme/core": ^0.1
		`

		const lendingDefs = `
			import:
			  - from: pkg:@acme/core
			    use: [Member]

			Loan:
			  is: Kind
			  definition: A book that a member has borrowed.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who has the book.
		`

		It("accepts embedded packages that find each other in packages/", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, metaManifest),
				rules.File("packages/core/package.of.yaml", coreManifest),
				rules.File("packages/core/defs/core.of.yaml", coreDefs),
				rules.File("packages/lending/package.of.yaml", lendingManifest),
				rules.File("packages/lending/defs/lending.of.yaml", lendingDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
