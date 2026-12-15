// SPDX-License-Identifier: Apache-2.0

package view

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VW2 in language/reference/view.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# warns" comment marks each line that the tool must
// report as a warning.
var _ = Describe("view", func() {

	Describe(rules.Rule("VW2"), func() {
		const styleInAView = `
			is: View
			style:  # warns
			  - select: { kind: Book }
			    color: crimson
		`

		It("warns of a key of a stylesheet in a view", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", styleInAView)))
			Expect(result).To(rules.Warn(
				"warning VW2: style is not a key of a view; the keys are is, title, description, stylesheet, show, hide, order, groups, anchors",
			))
		})

		//
		// ---
		//

		const showInAStylesheet = `
			is: Stylesheet
			show:  # warns
			  - { kind: Book }
		`

		It("warns of a key of a view in a stylesheet", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/printed.yaml", showInAStylesheet)))
			Expect(result).To(rules.Warn(
				"warning VW2: show is not a key of a stylesheet; the keys are is, title, description, extends, style, css, anchors",
			))
		})

		//
		// ---
		//

		const anotherCondition = `
			is: View
			show:
			  - { shelf: Shelf }  # warns
		`

		It("warns of a condition that selectors do not list", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", anotherCondition)))
			Expect(result).To(rules.Warn(
				"warning VW2: shelf is not a condition of a selector; the conditions are kind, link, valueType, action, actor, extends, tag, file, package, future, pending",
			))
		})

		//
		// ---
		//

		const twoGroupsOneTitle = `
			is: View
			groups:
			  - title: Things
			    select: [{ kind: Book }]
			  - title: Things  # warns
			    select: [{ kind: Shelf }]
		`

		It("warns of two groups with one title", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", twoGroupsOneTitle)))
			Expect(result).To(rules.Warn(
				"warning VW2: two groups have the title Things",
			))
		})

		//
		// ---
		//

		const aFileInOrderTwice = `
			is: View
			order:
			  - defs/library.of.yaml
			  - defs/library.of.yaml  # warns
		`

		It("warns of a file in order twice", func(ctx SpecContext) {
			result := rules.Check(ctx, library(rules.File("views/lending.yaml", aFileInOrderTwice)))
			Expect(result).To(rules.Warn(
				"warning VW2: defs/library.of.yaml is in order twice",
			))
		})
	})
})
