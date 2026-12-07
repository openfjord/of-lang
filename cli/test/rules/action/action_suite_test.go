// SPDX-License-Identifier: Apache-2.0

// Package action holds the specs for the rules in
// language/reference/action.md, one file per rule.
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
