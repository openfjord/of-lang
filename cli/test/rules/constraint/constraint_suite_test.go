// SPDX-License-Identifier: Apache-2.0

// Package constraint tests the rules of language/reference/constraint.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
package constraint

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestConstraint(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Constraint Rules")
}
