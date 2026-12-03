// SPDX-License-Identifier: Apache-2.0

package diag

import (
	"testing"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

func TestFormat(t *testing.T) {
	t.Parallel()
	cases := []struct {
		d    definitions.Diagnostic
		want string
	}{
		{definitions.Diagnostic{Message: "m"}, "m"},
		{definitions.Diagnostic{Pos: definitions.Pos{File: "a.yaml"}, Message: "m"}, "a.yaml: m"},
		{definitions.Diagnostic{Pos: definitions.Pos{File: "a.yaml", Line: 3, Column: 7}, Message: "m"}, "a.yaml:3:7: m"},
		{definitions.Diagnostic{Pos: definitions.Pos{File: "a.yaml", Line: 3, Column: 7}, Rule: "TS6", Message: "m"}, "a.yaml:3:7: m (TS6)"},
	}
	for _, c := range cases {
		if got := Format(c.d); got != c.want {
			t.Errorf("Format(%+v) = %q, want %q", c.d, got, c.want)
		}
	}
}

// FormatPos writes a place alone, with no ": " after it, so a message can
// point at a second place in the middle of a sentence.
func TestFormatPos(t *testing.T) {
	t.Parallel()
	if got := FormatPos(definitions.Pos{File: "a.yaml", Line: 45, Column: 1}); got != "a.yaml:45:1" {
		t.Errorf("FormatPos = %q", got)
	}
	if got := FormatPos(definitions.Pos{File: "a.yaml"}); got != "a.yaml" {
		t.Errorf("FormatPos with no line = %q", got)
	}
}
