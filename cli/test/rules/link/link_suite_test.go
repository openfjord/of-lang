// SPDX-License-Identifier: Apache-2.0

// Package link tests the rules of language/reference/link.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
package link

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestLink(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Link Rules")
}
