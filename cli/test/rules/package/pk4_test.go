// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK4 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK4" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK4"), func() {
		const exportsWithDocsManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  docs: [LendingRules]  # breaks PK4
		`

		It("rejects exports with docs", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportsWithDocsManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK4",
				"PK4: docs is not allowed here; allowed: [kinds links valueTypes actors]",
			))
		})

		//
		// ---
		//

		const manifestWithAnUnknownKeyManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			license: Apache-2.0  # breaks PK4
		`

		It("rejects a manifest with an unknown key", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, manifestWithAnUnknownKeyManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK4",
				"PK4: license is not allowed here; allowed: [package version authors rdfNamespace purpose dependsOn exports openFor tags]",
			))
		})

		//
		// ---
		//

		const manifestWithoutRdfnamespaceManifest = `
			package: "@acme/library"  # breaks PK4
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
		`

		It("rejects a manifest without rdfNamespace", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, manifestWithoutRdfnamespaceManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK4",
				"PK4: the manifest needs rdfNamespace:",
			))
		})

		//
		// ---
		//

		const manifestWithEachKeyManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  kinds: [Book]
			openFor:
			  - extend: Book
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
			dependsOn:
			  "@acme/org": ^1.2
		`

		const manifestWithEachKeyDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
		`

		const manifestWithEachKeyOrgDefs = `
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

		const manifestWithEachKeyOrgManifest = `
			package: "@acme/org"
			version: 1.2.0
			authors:
			  - Org team
			rdfNamespace: org
			exports:
			  kinds: [Team]
		`

		It("accepts a manifest with each key", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, manifestWithEachKeyManifest),
				rules.File(rules.DefsPath, manifestWithEachKeyDefs),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", manifestWithEachKeyOrgDefs),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", manifestWithEachKeyOrgManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
