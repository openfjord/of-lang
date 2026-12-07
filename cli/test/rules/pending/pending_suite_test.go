// SPDX-License-Identifier: Apache-2.0

// Package pending tests the rules of language/reference/pending.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
package pending

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPending(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Pending Rules")
}
