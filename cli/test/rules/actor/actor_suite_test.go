// SPDX-License-Identifier: Apache-2.0

// Package actor holds the specs for the rules in
// language/reference/actor.md, one file per rule.
package actor

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestActor(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Actor Rules")
}
