// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// PK5 of language/reference/package.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK5"), func() {
		const versionWithALabelManifest = `
			package: "@acme/library"  # breaks PK5
			version: 1.0.0-beta
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects a version with a label", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, versionWithALabelManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK5",
				"PK5: version must be MAJOR.MINOR.PATCH, such as 1.2.3, not \"1.0.0-beta\"",
			))
		})

		//
		// ---
		//

		const versionWithTwoNumbersManifest = `
			package: "@acme/library"  # breaks PK5
			version: 0.1
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects a version with two numbers", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, versionWithTwoNumbersManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK5",
				"PK5: version must be MAJOR.MINOR.PATCH, such as 1.2.3, not \"0.1\"",
			))
		})

		//
		// ---
		//

		const versionWithNumbersOfTwoDigitsManifest = `
			package: "@acme/library"
			version: 10.20.30
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("accepts a version with numbers of two digits", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, versionWithNumbersOfTwoDigitsManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
