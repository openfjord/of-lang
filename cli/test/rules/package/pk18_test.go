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

		It("rejects a purpose that is neither blueprint nor knowledge", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, purposeThatIsNeitherManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK18",
				`PK18: purpose is blueprint or knowledge, not "service"`,
			))
		})

		//
		// ---
		//

		const oldNameManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			purpose: app  # breaks PK18
		`

		It("rejects the old name app, and says to use blueprint", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, oldNameManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK18",
				`PK18: purpose app is the old name of blueprint: rename it`,
			))
		})

		//
		// ---
		//

		const blueprintPackageManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			purpose: blueprint
		`

		It("accepts a blueprint package", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, blueprintPackageManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
