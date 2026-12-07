// SPDX-License-Identifier: Apache-2.0

// Package kind tests the rules of language/reference/kind.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
package kind

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestKind(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Kind Rules")
}
