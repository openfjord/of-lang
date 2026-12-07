// SPDX-License-Identifier: Apache-2.0

// Package tag holds the specs for the rules in
// language/reference/tag.md, one file per rule.
package tag

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestTag(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Tag Rules")
}
