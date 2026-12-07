// SPDX-License-Identifier: Apache-2.0

// Package fact tests the rules of language/reference/fact.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
package fact

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFact(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Fact Rules")
}
