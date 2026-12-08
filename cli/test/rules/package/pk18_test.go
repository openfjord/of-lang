// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK18 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK18"), func() {
		const purposeThatIsNeitherManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			purpose: service  # breaks PK18
		`

		It("rejects a purpose that is neither implementation nor library", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, purposeThatIsNeitherManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK18",
				`PK18: purpose is implementation or library, not "service"`,
			))
		})

		//
		// ---
		//

		const implementationPackageManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			purpose: implementation
		`

		It("accepts an implementation package", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, implementationPackageManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
