// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC8 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC8" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC8"), func() {
		const exportedActionManifest = `
			package: "@acme/library"  # breaks AC8
			version: 0.1.0
			authors:
			  - Ana Lima <ana@acme.example>
			rdfNamespace: library
			exports:
			  kinds: [renewLoan]
		`

		const exportedActionDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			Librarian:
			  is: Actor
			  links:
			    worksAtDesk: exactly 1

			worksAtDesk:
			  is: Link
			  from: Librarian
			  to: Desk
			  reads: "{from} works at {to}"
			  definition: The desk where the librarian lends books.

			Desk:
			  is: Kind
			  definition: A counter where the library lends books.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
			  actors: [Librarian]
		`

		It("rejects an exported action", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.ManifestPath, exportedActionManifest),
				rules.File(rules.DefsPath, exportedActionDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC8",
				"AC8: exports renewLoan, an action; an action is internal to its package",
			))
		})
	})
})
