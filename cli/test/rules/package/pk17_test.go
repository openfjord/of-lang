// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK17 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK17" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK17"), func() {
		const authorWithAnUnknownKeyManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - name: Ana Lima
			    role: editor  # breaks PK17
			rdfNamespace: library
		`

		It("rejects an author with an unknown key", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, authorWithAnUnknownKeyManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK17",
				"PK17: role is not allowed here; allowed: [name email url]",
			))
		})

		//
		// ---
		//

		const authorWithoutANameManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - <ana@acme.example>  # breaks PK17
			rdfNamespace: library
		`

		It("rejects an author without a name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, authorWithoutANameManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK17",
				"PK17: author \"<ana@acme.example>\" must be a name, then an optional <email>, then an optional (web address)",
			))
		})

		//
		// ---
		//

		const emailWithoutAnAtSignManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana>  # breaks PK17
			rdfNamespace: library
		`

		It("rejects an email without an at sign", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, emailWithoutAnAtSignManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK17",
				"PK17: \"ana\" is not an email address",
			))
		})

		//
		// ---
		//

		const noAuthorsManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  []  # breaks PK17
			rdfNamespace: library
		`

		It("rejects no authors", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, noAuthorsManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK17",
				"PK17: authors lists one author or more",
			))
		})

		//
		// ---
		//

		const webAddressThatIsNotAbsoluteManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima (acme.example/ana)  # breaks PK17
			rdfNamespace: library
		`

		It("rejects a web address that is not absolute", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, webAddressThatIsNotAbsoluteManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK17",
				"PK17: \"acme.example/ana\" is not an absolute web address",
			))
		})

		//
		// ---
		//

		const authorsInEachFormManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - name: Ana Lima
			    email: ana@acme.example
			    url: https://acme.example/ana
			  - Ben Okafor (https://acme.example/ben)
			  - Cleo
			  - Dan <dan@acme.example> (https://acme.example/dan)
			rdfNamespace: library
		`

		It("accepts authors in each form", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, authorsInEachFormManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
