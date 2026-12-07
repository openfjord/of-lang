// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// PK15 of language/reference/package.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK15"), func() {
		const tagDeclaredTwiceManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs.
			  - name: lending  # breaks PK15
			    description: What the desk needs again.
		`

		It("rejects a tag declared twice", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagDeclaredTwiceManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK15",
				"PK15: the tag lending is declared twice",
			))
		})

		//
		// ---
		//

		const tagWithAnotherKeyManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs.
			    color: red  # breaks PK15
		`

		It("rejects a tag with another key", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagWithAnotherKeyManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK15",
				"PK15: color is not allowed here; allowed: [name description]",
			))
		})

		//
		// ---
		//

		const tagWithoutADescriptionManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending  # breaks PK15
		`

		It("rejects a tag without a description", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagWithoutADescriptionManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK15",
				"PK15: a tag needs a name and a description",
			))
		})

		//
		// ---
		//

		const twoTagsManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs.
			  - name: stock
			    description: What the buyers need.
		`

		It("accepts two tags", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, twoTagsManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
