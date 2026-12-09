// SPDX-License-Identifier: Apache-2.0

// Package annotations holds the specs for the rules in
// language/reference/annotations.md, one file per rule.
package annotations

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestAnnotations(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Annotations Rules")
}
