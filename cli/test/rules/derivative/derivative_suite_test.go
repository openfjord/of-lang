// SPDX-License-Identifier: Apache-2.0

// Package derivative holds the specs for the rules in
// language/reference/derivative.md, one file per rule.
package derivative

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDerivative(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Derivative Rules")
}
