// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK6 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK6" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK6"), func() {
		const packageNameThatStartsWithADigitManifest = `
			package: "2library"  # breaks PK6
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects a package name that starts with a digit", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, packageNameThatStartsWithADigitManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK6",
				"PK6: package name 2library must be lowercase letters, digits and hyphens, with a letter first, and an optional @namespace/ before it",
			))
		})

		//
		// ---
		//

		const packageNameWithACapitalLetterManifest = `
			package: "@acme/Library"  # breaks PK6
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects a package name with a capital letter", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, packageNameWithACapitalLetterManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK6",
				"PK6: package name @acme/Library must be lowercase letters, digits and hyphens, with a letter first, and an optional @namespace/ before it",
			))
		})

		//
		// ---
		//

		const packageNameWithDigitsAndHyphensAndNoNamespaceManifest = `
			package: city-library-2
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("accepts a package name with digits and hyphens and no namespace", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, packageNameWithDigitsAndHyphensAndNoNamespaceManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
