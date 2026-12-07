// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// FL18 of language/reference/files.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL18"), func() {
		const jsonFileNextToYamlFilesDefs = ""

		const jsonFileNextToYamlFilesExamplesMoreOfJson = `
			{"import": [{"from": "file:../defs/library.of.yaml", "use": ["Member"]}], "member/ben": {"is": "Fact", "kind": "Member"}}
		`

		It("rejects a JSON file next to YAML files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, jsonFileNextToYamlFilesDefs),
				rules.File("examples/more.of.json", jsonFileNextToYamlFilesExamplesMoreOfJson),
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
		`

		const ymlFileNextToYamlFilesExamplesMoreOfYml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Member]

			member/ben:
			  is: Fact
			  kind: Member
		`

		It("accepts a .yml file next to .yaml files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, ymlFileNextToYamlFilesDefs),
				rules.File("examples/more.of.yml", ymlFileNextToYamlFilesExamplesMoreOfYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
