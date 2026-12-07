// SPDX-License-Identifier: Apache-2.0

// Package pending holds the specs for the rules in
// language/reference/pending.md, one file per rule.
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
