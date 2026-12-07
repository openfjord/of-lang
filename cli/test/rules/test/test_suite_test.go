// SPDX-License-Identifier: Apache-2.0

// Package test tests the rules of language/reference/test.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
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
