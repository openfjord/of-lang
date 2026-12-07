// SPDX-License-Identifier: Apache-2.0

// Package pkg tests the rules of language/reference/package.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
package pkg

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPackage(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Package Rules")
}
