// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK1 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK1"), func() {
		const anotherFolderAtTheTopNotesTodoMd = `
			notes
		`

		It("rejects another folder at the top", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("notes/todo.md", anotherFolderAtTheTopNotesTodoMd),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK1",
				"PK1: the top level of a package holds only the manifest, the lock file, README.md, defs/, docs/, examples/, packages/, tests/ and views/",
			))
		})

		//
		// ---
		//

		const twoManifestsManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		const twoManifestsPackageOfYml = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects two manifests", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, twoManifestsManifest),
				rules.File("package.of.yml", twoManifestsPackageOfYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK1",
				"PK1: a package has package.of.yaml or package.of.yml, not both",
			))
		})

		//
		// ---
		//

		It("accepts another folder with no files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("notes/", ""),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const lockFileAndDocsAtTheTopDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const lockFileAndDocsAtTheTopFines = `
			# Fines

			A late book costs a fine.
		`

		const lockFileAndDocsAtTheTopLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		const lockFileAndDocsAtTheTopPackageOfLockYaml = `
			{}
		`

		It("accepts a lock file and docs at the top", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, lockFileAndDocsAtTheTopDefs),
				rules.File("docs/fines.md", lockFileAndDocsAtTheTopFines),
				rules.File("docs/lending.md", lockFileAndDocsAtTheTopLending),
				rules.File("package.of.lock.yaml", lockFileAndDocsAtTheTopPackageOfLockYaml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const manifestNamedPackageOfYmlPackageOfYml = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		const readmeAtTheTopReadmeMd = `
			# The library

			What a library holds: [books](defs/library.of.yaml#Book).
		`

		const readmeAtTheTopDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("accepts a README at the top", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, readmeAtTheTopDefs),
				rules.File("README.md", readmeAtTheTopReadmeMd),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const anotherMarkdownFileAtTheTopNotesMd = `
			# Notes
		`

		It("rejects another Markdown file at the top", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("NOTES.md", anotherMarkdownFileAtTheTopNotesMd),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK1",
				"PK1: the top level of a package holds only the manifest, the lock file, README.md, defs/, docs/, examples/, packages/, tests/ and views/",
			))
		})

		//
		// ---
		//

		const viewsAtTheTopView = `
			is: View
			title: Lending
		`

		It("accepts views/", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("views/lending.yaml", viewsAtTheTopView),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		It("accepts a manifest named package.of.yml", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.of.yml", manifestNamedPackageOfYmlPackageOfYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const manifestWithTheOldNamePackageYaml = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects a manifest with the old name package.yaml", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.yaml", manifestWithTheOldNamePackageYaml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK1",
				"PK1: package.yaml is the old name of the manifest: rename it to package.of.yaml",
			))
		})

		//
		// ---
		//

		const manifestWithTheOldNamePackageYml = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects a manifest with the old name package.yml", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.yml", manifestWithTheOldNamePackageYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK1",
				"PK1: package.yml is the old name of the manifest: rename it to package.of.yml",
			))
		})

		//
		// ---
		//

		const manifestWithBothNamesManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		const manifestWithBothNamesPackageYaml = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects a manifest with the old name beside the new one", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, manifestWithBothNamesManifest),
				rules.File("package.yaml", manifestWithBothNamesPackageYaml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK1",
				"PK1: package.yaml is the old name of the manifest, and the package has package.of.yaml: remove package.yaml",
			))
		})

		//
		// ---
		//

		const dependencyWithTheOldNameManifest = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			dependsOn:
			  "@acme/org": ^1.0
		`

		const dependencyWithTheOldNameOrgManifest = `
			package: "@acme/org"
			version: 1.0.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: org
			exports:
			  kinds: [Team]
		`

		const dependencyWithTheOldNameOrgDefs = `
			Team:
			  is: Kind
			  definition: A group of people who work together.
		`

		It("rejects a dependency whose manifest has the old name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, dependencyWithTheOldNameManifest),
				rules.File(".of-lang/packages/@acme/org/package.yaml", dependencyWithTheOldNameOrgManifest),
				rules.File(".of-lang/packages/@acme/org/defs/org.of.yaml", dependencyWithTheOldNameOrgDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK1",
				"PK1: package.yaml is the old name of the manifest: rename it to package.of.yaml",
			))
		})
	})
})
