// SPDX-License-Identifier: Apache-2.0

// Package constraint holds the specs for the rules in
// language/reference/constraint.md, one file per rule.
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
