// SPDX-License-Identifier: Apache-2.0

// Package files tests the rules of language/reference/files.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
package files

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFiles(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Files Rules")
}
