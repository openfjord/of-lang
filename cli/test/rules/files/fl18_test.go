// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL18 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL18"), func() {
		const jsonFileNextToYamlFilesDefs = ""

		const jsonFileNextToYamlFilesExamplesMoreOfJson = `
			{"import": [{"from": "file:../../defs/library.of.yaml", "use": ["Member"]}], "member/ben": {"is": "Fact", "kind": "Member"}}
		`

		It("rejects a JSON file next to YAML files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, jsonFileNextToYamlFilesDefs),
				rules.File("docs/examples/more.of.json", jsonFileNextToYamlFilesExamplesMoreOfJson),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL18",
				"FL18: this file is JSON, but defs/library.of.yaml is YAML; all the files of a package use one form",
			))
		})

		//
		// ---
		//

		const ymlFileNextToYamlFilesDefs = `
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

		const ymlFileNextToYamlFilesExamplesMoreOfYml = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ben:
			  is: Fact
			  kind: Member
		`

		It("accepts a .yml file next to .yaml files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, ymlFileNextToYamlFilesDefs),
				rules.File("docs/examples/more.of.yml", ymlFileNextToYamlFilesExamplesMoreOfYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
