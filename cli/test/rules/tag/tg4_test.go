// SPDX-License-Identifier: Apache-2.0

package tag

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// TG4 of language/reference/tag.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("tag", func() {

	Describe(rules.Rule("TG4"), func() {
		const tagListedTwiceManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			tags:
			  - name: lending
			    description: What the desk needs to lend books.
		`

		const tagListedTwiceDefs = `
			Book:
			  is: Kind
			  tags: [lending, lending]  # breaks TG4
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
		`

		It("rejects a tag listed twice", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, tagListedTwiceManifest),
				rules.File(rules.DefsPath, tagListedTwiceDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("TG4",
				"TG4: the tag lending is listed twice",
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
			    description: What the desk needs to lend books.
			  - name: stock
			    description: What the buyers need.
		`

		const twoTagsDefs = `
			Book:
			  is: Kind
			  tags: [lending, stock]
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
		`

		const twoTagsFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts two tags", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, twoTagsManifest),
				rules.File(rules.DefsPath, twoTagsDefs),
				rules.File("examples/busy-week.of.yaml", twoTagsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
