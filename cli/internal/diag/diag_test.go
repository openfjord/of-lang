// SPDX-License-Identifier: Apache-2.0

package diag

import "testing"

func TestFormat(t *testing.T) {
	t.Parallel()
	cases := []struct {
		d    Diagnostic
		want string
	}{
		{Diagnostic{Message: "m"}, "m"},
		{Diagnostic{Pos: Pos{File: "a.yaml"}, Message: "m"}, "a.yaml: m"},
		{Diagnostic{Pos: Pos{File: "a.yaml", Line: 3, Column: 7}, Message: "m"}, "a.yaml:3:7: m"},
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
	if got := FormatPos(Pos{File: "a.yaml", Line: 45, Column: 1}); got != "a.yaml:45:1" {
		t.Errorf("FormatPos = %q", got)
	}
	if got := FormatPos(Pos{File: "a.yaml"}); got != "a.yaml" {
		t.Errorf("FormatPos with no line = %q", got)
	}
}
