// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// FL3 of language/reference/files.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL3"), func() {
		const keyTwiceInOneMapping = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  definition: A reader.  # breaks FL3
		`

		It("rejects a key twice in one mapping", func(ctx SpecContext) {
			library := rules.Defs(keyTwiceInOneMapping)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL3",
				"FL3: definition appears twice",
			))
		})

		//
		// ---
		//

		const statementTwiceInOneFile = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			Member:  # breaks FL3
			  is: Kind
			  definition: A reader.
		`

		It("rejects a statement twice in one file", func(ctx SpecContext) {
			library := rules.Defs(statementTwiceInOneFile)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL3",
				"FL3: Member appears twice",
			))
		})

		//
		// ---
		//

		const sameKeyInTwoMappings = `
			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
		`

		It("accepts the same key in two mappings", func(ctx SpecContext) {
			library := rules.Defs(sameKeyInTwoMappings)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
