// SPDX-License-Identifier: Apache-2.0

// Package fact holds the specs for the rules in
// language/reference/fact.md, one file per rule.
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
