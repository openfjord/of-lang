// SPDX-License-Identifier: Apache-2.0

// Package files holds the specs for the rules in
// language/reference/files.md, one file per rule.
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
