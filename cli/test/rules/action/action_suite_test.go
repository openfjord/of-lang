// SPDX-License-Identifier: Apache-2.0

// Package action tests the rules of language/reference/action.md: one file
// for each rule, with a case that breaks it and a case that keeps it.
package action

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestAction(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Action Rules")
}
