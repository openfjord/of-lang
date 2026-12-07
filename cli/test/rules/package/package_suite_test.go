// SPDX-License-Identifier: Apache-2.0

// Package pkg holds the specs for the rules in
// language/reference/package.md, one file per rule.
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
