// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL15 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL15"), func() {
		const fileThatEndsInYamlWithoutOfExamplesMoreYaml = `
			member/ben:
			  is: Fact
			  kind: Member
		`

		It("rejects a file that ends in .yaml without .of", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("docs/examples/more.yaml", fileThatEndsInYamlWithoutOfExamplesMoreYaml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL15",
				"FL15: files in defs/, docs/examples/ and tests/ end in .of.yaml, .of.yml or .of.json, and docs in defs/ in .of.md",
			))
		})

		//
		// ---
		//

		const fileWithAnotherEndingExamplesNotesTxt = `
			notes
		`

		It("rejects a file with another ending", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("docs/examples/notes.txt", fileWithAnotherEndingExamplesNotesTxt),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL15",
				"FL15: files in defs/, docs/examples/ and tests/ end in .of.yaml, .of.yml or .of.json, and docs in defs/ in .of.md",
			))
		})

		//
		// ---
		//

		const fileThatEndsInOfYmlDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			referredBy:
			  is: Link
			  from: Member
			  to: Member
			  reads: "{from} was referred by {to}"
			  definition: The member who brought this member to the library.
		`

		const fileThatEndsInOfYmlExamplesMoreOfYml = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ben:
			  is: Fact
			  kind: Member
		`

		It("accepts a file that ends in .of.yml", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fileThatEndsInOfYmlDefs),
				rules.File("docs/examples/more.of.yml", fileThatEndsInOfYmlExamplesMoreOfYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
