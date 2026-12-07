// SPDX-License-Identifier: Apache-2.0

// Package kind holds the specs for the rules in
// language/reference/kind.md, one file per rule.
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
