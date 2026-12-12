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
				"PK1: the top level of a package holds only the manifest, the lock file, README.md, defs/, docs/, examples/, packages/, styles/ and tests/",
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

		const twoManifestsPackageYml = `
			package: "@acme/library"
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
		`

		It("rejects two manifests", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, twoManifestsManifest),
				rules.File("package.yml", twoManifestsPackageYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK1",
				"PK1: a package has package.yaml or package.yml, not both",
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

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md
		`

		const lockFileAndDocsAtTheTopFines = `
			# Fines

			A late book costs a fine.
		`

		const lockFileAndDocsAtTheTopLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		const lockFileAndDocsAtTheTopPackageLockYaml = `
			{}
		`

		It("accepts a lock file and docs at the top", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, lockFileAndDocsAtTheTopDefs),
				rules.File("docs/fines.md", lockFileAndDocsAtTheTopFines),
				rules.File("docs/lending.md", lockFileAndDocsAtTheTopLending),
				rules.File("package.lock.yaml", lockFileAndDocsAtTheTopPackageLockYaml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const manifestNamedPackageYmlPackageYml = `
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
				"PK1: the top level of a package holds only the manifest, the lock file, README.md, defs/, docs/, examples/, packages/, styles/ and tests/",
			))
		})

		//
		// ---
		//

		const stylesheetsAtTheTopStyle = `
			title: Lending
			show:
			  - { kind: Book }
		`

		It("accepts styles/, which the language ignores", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("styles/lending.yaml", stylesheetsAtTheTopStyle),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		It("accepts a manifest named package.yml", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("package.yml", manifestNamedPackageYmlPackageYml),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
