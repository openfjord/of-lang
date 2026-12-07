// SPDX-License-Identifier: Apache-2.0

package tag

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// TG2 of language/reference/tag.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("tag", func() {

	Describe(rules.Rule("TG2"), func() {
		const tagInUppercamelcaseManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: Lending  # breaks TG2
			    description: What the desk needs to lend books.
		`

		It("rejects a tag in UpperCamelCase", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagInUppercamelcaseManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG2",
				"TG2: the tag Lending must be lowerCamelCase",
			))
		})

		//
		// ---
		//

		const tagInLowercamelcaseManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lendingDesk
			    description: What the desk needs to lend books.
		`

		It("accepts a tag in lowerCamelCase", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagInLowercamelcaseManifest),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
