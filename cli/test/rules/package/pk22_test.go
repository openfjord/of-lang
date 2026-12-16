// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK22 in language/reference/package.md.
// Each It() runs of-lang on the files in the constants just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK22"), func() {
		const docsThatTheToolDoesNotReadDefs = `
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

		const docsThatTheToolDoesNotReadGuide = `
			# How to use the package

			See [the notes](nope.md).
		`

		It("accepts a broken link in docs/, which the tool does not read", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docsThatTheToolDoesNotReadDefs),
				rules.File("docs/guide.md", docsThatTheToolDoesNotReadGuide),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
