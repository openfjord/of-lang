// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// KD13 of language/reference/kind.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD13"), func() {
		const narrowerKindThatDeclaresAFieldOfTheBroaderKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.
			  fields:
			    title: { type: string, maxLength: 30 }  # breaks KD13
		`

		It("rejects a narrower kind that declares a field of the broader kind", func(ctx SpecContext) {
			library := rules.Defs(narrowerKindThatDeclaresAFieldOfTheBroaderKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD13",
				"KD13: ReferenceBook declares title, which it already has from a kind it extends; put a stricter rule in a constraint",
			))
		})

		//
		// ---
		//

		const narrowerKindWithAFieldOfItsOwn = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.
			  fields:
			    room: { type: string }
		`

		It("accepts a narrower kind with a field of its own", func(ctx SpecContext) {
			library := rules.Defs(narrowerKindWithAFieldOfItsOwn)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
