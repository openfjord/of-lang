// SPDX-License-Identifier: Apache-2.0

// Package link holds the specs for the rules in
// language/reference/link.md, one file per rule.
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
