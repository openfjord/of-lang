// SPDX-License-Identifier: Apache-2.0

// Package view holds the specs for the rules in
// language/reference/view.md, one file per rule.
package view

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestView(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "View Rules")
}
