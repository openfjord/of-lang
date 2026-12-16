// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK19 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK19"), func() {
		const noReadmeDefs = `
			Book:
			  is: Kind
			  definition: A printed work that the library lends.
		`

		It("rejects a package with no README.md", func(ctx SpecContext) {
			library := rules.OmitReadme(rules.Pkg(
				rules.File(rules.DefsPath, noReadmeDefs),
			))
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK19",
				"PK19: the package has no README.md",
			))
		})

		//
		// ---
		//

		const orgManifest = `
			package: "@acme/org"
			version: 1.0.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: org
			exports:
			  kinds: [Team]
		`

		const orgDefs = `
			Team:
			  is: Kind
			  definition: A group of people who work together.
		`

		const dependencyWithNoReadmeManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.0.0
		`

		It("rejects a dependency with no README.md", func(ctx SpecContext) {
			library := rules.OmitReadme(rules.Pkg(
				rules.File(rules.ManifestPath, dependencyWithNoReadmeManifest),
				rules.File("README.md", "# @acme/library\n"),
				rules.File(".of-lang/packages/@acme/org/package.of.yaml", orgManifest),
				rules.File(".of-lang/packages/@acme/org/defs/team.of.yaml", orgDefs),
			))
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK19",
				"PK19: the package has no README.md",
			))
		})

		//
		// ---
		//

		const readmeAtTheTopDefs = `
			Book:
			  is: Kind
			  definition: A printed work that the library lends.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("accepts a package with README.md at its top", func(ctx SpecContext) {
			library := rules.OmitReadme(rules.Pkg(
				rules.File("README.md", "# @acme/library\n\nThe books of the library.\n"),
				rules.File(rules.DefsPath, readmeAtTheTopDefs),
			))
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
