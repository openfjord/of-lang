// SPDX-License-Identifier: Apache-2.0

// Package future holds the specs for the rules in
// language/reference/future.md, one file per rule.
package future

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFuture(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Future Rules")
}
