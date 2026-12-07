// SPDX-License-Identifier: Apache-2.0

// Package derivative tests the rules of language/reference/derivative.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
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
