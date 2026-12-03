// SPDX-License-Identifier: Apache-2.0

package definitions

// Pos is a place in a file, kept so every problem points at what caused it.
type Pos struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// Diagnostic is one problem found in a user's files. Rule is the id of the
// rule in the language reference that the problem breaks, such as TS6, so a
// caller can link to it or filter by it. It is empty when the problem is not
// about a rule of the language, such as a file that is not valid YAML.
type Diagnostic struct {
	Pos     Pos    `json:"pos"`
	Rule    string `json:"rule,omitzero"`
	Message string `json:"message"`
}
