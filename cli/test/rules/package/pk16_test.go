// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK16 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK16"), func() {
		const twoLockFilesPackageLockYaml = `
			{}
		`

		const twoLockFilesPackageLockYml = `
			{}
		`

		It("rejects two lock files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.lock.yaml", twoLockFilesPackageLockYaml),
				rules.File("package.lock.yml", twoLockFilesPackageLockYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK16",
				"PK16: a package has package.lock.yaml or package.lock.yml, not both",
			))
		})

		//
		// ---
		//

		const lockFileNamedPackageLockYmlPackageLockYml = `
			{}
		`

		It("accepts a lock file named package.lock.yml", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.lock.yml", lockFileNamedPackageLockYmlPackageLockYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
