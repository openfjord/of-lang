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
		const twoLockFilesPackageOfLockYaml = `
			{}
		`

		const twoLockFilesPackageOfLockYml = `
			{}
		`

		It("rejects two lock files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.of.lock.yaml", twoLockFilesPackageOfLockYaml),
				rules.File("package.of.lock.yml", twoLockFilesPackageOfLockYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK16",
				"PK16: a package has package.of.lock.yaml or package.of.lock.yml, not both",
			))
		})

		//
		// ---
		//

		const lockFileNamedPackageOfLockYmlPackageOfLockYml = `
			{}
		`

		It("accepts a lock file named package.of.lock.yml", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.of.lock.yml", lockFileNamedPackageOfLockYmlPackageOfLockYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const lockFileWithTheOldNamePackageLockYaml = `
			{}
		`

		It("rejects a lock file with the old name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.lock.yaml", lockFileWithTheOldNamePackageLockYaml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK16",
				"PK16: package.lock.yaml is the old name of the lock file: rename it to package.of.lock.yaml",
			))
		})

		//
		// ---
		//

		const lockFileWithBothNamesPackageOfLockYaml = `
			{}
		`

		const lockFileWithBothNamesPackageLockYaml = `
			{}
		`

		It("rejects a lock file with the old name beside the new one", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.of.lock.yaml", lockFileWithBothNamesPackageOfLockYaml),
				rules.File("package.lock.yaml", lockFileWithBothNamesPackageLockYaml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK16",
				"PK16: package.lock.yaml is the old name of the lock file, and the package has package.of.lock.yaml: remove package.lock.yaml",
			))
		})
	})
})
