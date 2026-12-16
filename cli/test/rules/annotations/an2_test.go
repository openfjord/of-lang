// SPDX-License-Identifier: Apache-2.0

package annotations

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AN2 in language/reference/annotations.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AN2" comment marks each line that the
// tool must report.
var _ = Describe("annotations", func() {

	Describe(rules.Rule("AN2"), func() {
		const keysWithAndWithoutAPrefix = `
			Shelf:
			  is: Kind
			  annotations:
			    docs.example.com/owner: reading-room
			    my-tool.example/last_check.v2: "ok"
			    Owner: reading-room
			    a: "b"
			  definition: A shelf in the reading room.

			nextToShelf:
			  is: Link
			  from: Shelf
			  to: Shelf
			  reads: "{from} is next to {to}"
			  definition: The shelf beside this shelf.
		`

		It("accepts names with and without a domain in front", func(ctx SpecContext) {
			library := rules.Defs(keysWithAndWithoutAPrefix)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const keysThatAreNotAnnotationKeys = `
			Shelf:
			  is: Kind
			  annotations:
			    Docs.Example.com/owner: reading-room  # breaks AN2
			    docs.example.com/: reading-room       # breaks AN2
			    a/b/c: reading-room                   # breaks AN2
			    -owner: reading-room                  # breaks AN2
			    owner name: reading-room              # breaks AN2
			  definition: A shelf in the reading room.
		`

		It("rejects keys that are not a name with an optional domain", func(ctx SpecContext) {
			library := rules.Defs(keysThatAreNotAnnotationKeys)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AN2",
				`AN2: "Docs.Example.com/owner" is not an annotation key: a name, with an optional domain and / in front of it`,
				`AN2: "docs.example.com/" is not an annotation key: a name, with an optional domain and / in front of it`,
				`AN2: "a/b/c" is not an annotation key: a name, with an optional domain and / in front of it`,
				`AN2: "-owner" is not an annotation key: a name, with an optional domain and / in front of it`,
				`AN2: "owner name" is not an annotation key: a name, with an optional domain and / in front of it`,
			))
		})
	})
})
