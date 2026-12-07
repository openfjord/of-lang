// SPDX-License-Identifier: Apache-2.0

// Package test holds the specs for the rules in
// language/reference/test.md, one file per rule.
package test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestTest(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Test Rules")
}
